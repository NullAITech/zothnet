package discovery

import (
	"net"
	"testing"
	"time"

	"github.com/1nc0gn30/zothnet/pkg/identity"
)

func TestPresenceTXT_SignVerifyAndTamperRejection(t *testing.T) {
	id, err := identity.Generate("Cipher-Alpha")
	if err != nil {
		t.Fatal(err)
	}
	txt, err := SignPresenceTXT(id, 42069)
	if err != nil {
		t.Fatalf("SignPresenceTXT failed: %v", err)
	}
	if err := VerifyPresenceTXT(txt, time.Now(), MaxBeaconClockSkew); err != nil {
		t.Fatalf("expected valid signed TXT to verify, got: %v", err)
	}

	// 1. Tamper with alias -> must fail Ed25519 verify
	tamperedAlias := *txt
	tamperedAlias.Alias = "Evil-Spoof"
	if err := VerifyPresenceTXT(&tamperedAlias, time.Now(), MaxBeaconClockSkew); err == nil {
		t.Fatalf("expected tampered alias to fail signature verification")
	}

	// 2. Tamper with port -> must fail
	tamperedPort := *txt
	tamperedPort.Port = 31337
	if err := VerifyPresenceTXT(&tamperedPort, time.Now(), MaxBeaconClockSkew); err == nil {
		t.Fatalf("expected tampered port to fail signature verification")
	}

	// 3. Stale timestamp (>120s old) -> must fail
	stale := *txt
	stale.Timestamp = time.Now().Add(-5 * time.Minute).Unix()
	if err := VerifyPresenceTXT(&stale, time.Now(), MaxBeaconClockSkew); err == nil {
		t.Fatalf("expected stale timestamp to fail verification")
	}

	// 4. Mismatched fingerprint -> must fail
	badFP := *txt
	badFP.Fingerprint = "0000000000000000"
	if err := VerifyPresenceTXT(&badFP, time.Now(), MaxBeaconClockSkew); err == nil {
		t.Fatalf("expected mismatched fingerprint to fail verification")
	}

	// 5. Roundtrip via TXT map
	rt := PresenceTXTFromMap(txt.ToMap())
	if err := VerifyPresenceTXT(rt, time.Now(), MaxBeaconClockSkew); err != nil {
		t.Fatalf("TXT map roundtrip failed verification: %v", err)
	}
}

func TestNearbyManager_ReplayProtectionAndTransportMerge(t *testing.T) {
	localID, err := identity.Generate("Phantom-Local")
	if err != nil {
		t.Fatal(err)
	}
	remoteID, err := identity.Generate("Vortex-Peer")
	if err != nil {
		t.Fatal(err)
	}

	mgr := NewNearbyManager(localID.BoxPubHex)

	// Step 1: Wi-Fi scan sees P2P MAC + RSSI first (unverified scan hint)
	scanPeer, err := mgr.Ingest(NearbyInjectRequest{
		SSID:          "DIRECT-ZOTH-VORTEX",
		DeviceAddress: "aa:bb:cc:dd:ee:01",
		Transport:     TransportWifiScan,
		RSSI:          -52,
		FrequencyMHz:  5180,
	})
	if err != nil {
		t.Fatalf("scan ingest failed: %v", err)
	}
	if scanPeer.CryptoVerified {
		t.Fatalf("scan-only peer must not be marked crypto_verified")
	}

	// Step 2: Wi-Fi Direct DNS-SD returns Ed25519-signed TXT for the same MAC
	txt1, err := SignPresenceTXT(remoteID, 42069)
	if err != nil {
		t.Fatal(err)
	}
	p2pReq := NearbyInjectRequest{
		BoxPubHex:       txt1.BoxPubHex,
		SignPubHex:      txt1.SignPubHex,
		Fingerprint:     txt1.Fingerprint,
		Alias:           txt1.Alias,
		DeviceAddress:   "aa:bb:cc:dd:ee:01",
		Port:            txt1.Port,
		Transport:       TransportWifiDirect,
		RSSI:            -48,
		BeaconVersion:   txt1.Version,
		BeaconTimestamp: txt1.Timestamp,
		BeaconNonce:     txt1.Nonce,
		BeaconSignature: txt1.Signature,
	}
	verifiedPeer, err := mgr.Ingest(p2pReq)
	if err != nil {
		t.Fatalf("valid signed wifi_direct ingest failed: %v", err)
	}
	if !verifiedPeer.CryptoVerified {
		t.Fatalf("expected peer to be crypto_verified after valid Ed25519 TXT")
	}

	// Step 3: Replaying the exact same signed beacon nonce must be rejected!
	if _, err := mgr.Ingest(p2pReq); err == nil {
		t.Fatalf("expected replayed beacon nonce to be rejected")
	}

	// Step 4: Tampered signature must be rejected!
	forged := p2pReq
	forged.BeaconNonce = "1122334455667788"
	forged.Alias = "Forged-Imposter"
	if _, err := mgr.Ingest(forged); err == nil {
		t.Fatalf("expected forged signature to be rejected")
	}

	// Step 5: Fresh mDNS discovery with IP merges into the SAME single peer entry!
	txt2, err := SignPresenceTXT(remoteID, 42069)
	if err != nil {
		t.Fatal(err)
	}
	mergedPeer, err := mgr.Ingest(NearbyInjectRequest{
		BoxPubHex:       txt2.BoxPubHex,
		SignPubHex:      txt2.SignPubHex,
		Fingerprint:     txt2.Fingerprint,
		Alias:           txt2.Alias,
		IP:              "192.168.49.1",
		Port:            42069,
		Transport:       TransportMDNS,
		BeaconVersion:   txt2.Version,
		BeaconTimestamp: txt2.Timestamp,
		BeaconNonce:     txt2.Nonce,
		BeaconSignature: txt2.Signature,
	})
	if err != nil {
		t.Fatalf("mDNS merge ingest failed: %v", err)
	}

	snap := mgr.Snapshot(nil)
	if snap.Count != 1 {
		t.Fatalf("expected scan + wifi_direct + mdns to merge into 1 peer, got %d", snap.Count)
	}
	if snap.VerifiedCount != 1 {
		t.Fatalf("expected 1 verified peer, got %d", snap.VerifiedCount)
	}
	if snap.ReplayDrops < 1 || snap.RejectedBeacons < 2 {
		t.Fatalf("expected replay_drops>=1 and rejected_beacons>=2, got replay=%d rejected=%d", snap.ReplayDrops, snap.RejectedBeacons)
	}
	if mergedPeer.Endpoint != "192.168.49.1:42069" || len(mergedPeer.Transports) != 3 {
		t.Fatalf("expected merged endpoint and 3 transports, got endpoint=%q transports=%v", mergedPeer.Endpoint, mergedPeer.Transports)
	}
}

func TestMDNSAnnouncementRoundtrip(t *testing.T) {
	id, err := identity.Generate("Obsidian-MDNS")
	if err != nil {
		t.Fatal(err)
	}
	txt, err := SignPresenceTXT(id, 42069)
	if err != nil {
		t.Fatal(err)
	}
	raw := buildMDNSAnnouncement(txt, net.ParseIP("192.168.1.44"))
	if len(raw) == 0 {
		t.Fatalf("expected non-empty mDNS announcement")
	}

	req, ok := parseMDNSZothResponse(raw, &net.UDPAddr{IP: net.ParseIP("192.168.1.44"), Port: 5353})
	if !ok {
		t.Fatalf("failed to parse own mDNS announcement")
	}
	if req.BoxPubHex != txt.BoxPubHex || req.IP != "192.168.1.44" || req.Port != 42069 || req.Transport != TransportMDNS {
		t.Fatalf("unexpected parsed mDNS request: %+v", req)
	}

	// Parsed fields must pass strict Ed25519 verification
	parsedTXT := &PresenceTXT{
		Version:     req.BeaconVersion,
		BoxPubHex:   req.BoxPubHex,
		SignPubHex:  req.SignPubHex,
		Fingerprint: req.Fingerprint,
		Alias:       req.Alias,
		Port:        req.Port,
		Timestamp:   req.BeaconTimestamp,
		Nonce:       req.BeaconNonce,
		Signature:   req.BeaconSignature,
	}
	if err := VerifyPresenceTXT(parsedTXT, time.Now(), MaxBeaconClockSkew); err != nil {
		t.Fatalf("parsed mDNS TXT failed Ed25519 verification: %v", err)
	}
}
