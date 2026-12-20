package discovery

import (
	"testing"
)

func TestAndroidModeSkipsNetlinkAndUsesHostNetTable(t *testing.T) {
	t.Setenv("ZOTHNET_ANDROID_MODE", "1")
	ResetHostNetInfo()
	defer ResetHostNetInfo()

	if !IsAndroidNetlinkRestricted() {
		t.Fatal("expected IsAndroidNetlinkRestricted() == true when ZOTHNET_ANDROID_MODE=1")
	}

	// Empty table: must not fall back to net.InterfaceAddrs/net.Interfaces
	if ips := LocalIPv4s(); len(ips) != 0 {
		t.Fatalf("expected 0 local IPs before Android host-net push, got %v", ips)
	}
	if first := FirstLocalIPv4(); first != nil {
		t.Fatalf("expected nil FirstLocalIPv4 before host-net push, got %v", first)
	}

	// Fallback broadcast targets must always include 255.255.255.255 + 239.42.69.1
	fallbackTargets := GetBroadcastTargets(DefaultBeaconPort)
	foundBcast := false
	foundMcast := false
	for _, addr := range fallbackTargets {
		if addr.IP.String() == "255.255.255.255" && addr.Port == DefaultBeaconPort {
			foundBcast = true
		}
		if addr.IP.String() == MulticastGroupIP && addr.Port == DefaultBeaconPort {
			foundMcast = true
		}
	}
	if !foundBcast || !foundMcast || len(fallbackTargets) != 2 {
		t.Fatalf("unexpected Android fallback broadcast targets: %+v", fallbackTargets)
	}

	// Inject live Android Wi-Fi + Wi-Fi Direct P2P subnet addresses
	SetHostNetInfoWithSource(
		[]string{"192.168.1.42/24", "192.168.49.1", "127.0.0.1", "not-an-ip", "255.255.255.255"},
		[]string{"192.168.1.255", "192.168.49.255", "127.0.0.1"},
		"android-connectivity-manager",
	)

	ips := LocalIPv4s()
	if len(ips) != 2 || ips[0] != "192.168.1.42" || ips[1] != "192.168.49.1" {
		t.Fatalf("unexpected sanitized local IPs: %v", ips)
	}
	if first := FirstLocalIPv4(); first == nil || first.String() != "192.168.1.42" {
		t.Fatalf("unexpected FirstLocalIPv4: %v", first)
	}

	targets := GetBroadcastTargets(42069)
	targetSet := make(map[string]bool, len(targets))
	for _, tgt := range targets {
		targetSet[tgt.String()] = true
	}
	for _, want := range []string{"255.255.255.255:42069", "239.42.69.1:42069", "192.168.1.255:42069", "192.168.49.255:42069"} {
		if !targetSet[want] {
			t.Fatalf("missing expected broadcast target %s in %v", want, targets)
		}
	}
	if len(targets) != 4 {
		t.Fatalf("expected exactly 4 targets in Android mode (no OS netlink enumeration), got %d: %v", len(targets), targets)
	}
}
