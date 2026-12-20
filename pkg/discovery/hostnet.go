package discovery

import (
	"net"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

// HostNetInfo captures Android-safe host IPv4 addresses and subnet broadcast targets.
type HostNetInfo struct {
	LocalIPs    []string  `json:"local_ips"`
	Broadcasts  []string  `json:"broadcasts"`
	AndroidMode bool      `json:"android_mode"`
	Source      string    `json:"source,omitempty"`
	UpdatedAt   time.Time `json:"updated_at,omitempty"`
}

var (
	hostNetMu      sync.RWMutex
	hostLocalIPs   []string
	hostBroadcasts []string
	hostNetSource  string
	hostNetUpdated time.Time
)

// IsAndroidNetlinkRestricted returns true when running on Android or when
// ZOTHNET_ANDROID_MODE=1 is set. On Android 11+ (targetSdk>=30, especially
// Android 17 SELinux untrusted_app_34), net.Interfaces() and net.InterfaceAddrs()
// attempt to bind a netlink_route_socket which is blocked by SELinux.
func IsAndroidNetlinkRestricted() bool {
	if runtime.GOOS == "android" {
		return true
	}
	v := strings.TrimSpace(os.Getenv("ZOTHNET_ANDROID_MODE"))
	return v == "1" || strings.EqualFold(v, "true") || strings.EqualFold(v, "yes")
}

// SetHostNetInfo updates the Android-safe host IPv4 and subnet broadcast table
// pushed by Android Java via ConnectivityManager.getLinkProperties() and WifiP2pManager.
func SetHostNetInfo(localIPs []string, broadcasts []string) {
	SetHostNetInfoWithSource(localIPs, broadcasts, "host-net-api")
}

// SetHostNetInfoWithSource updates the host network table with an explicit provenance label.
func SetHostNetInfoWithSource(localIPs []string, broadcasts []string, source string) {
	cleanLocals := sanitizeIPv4List(localIPs, false)
	cleanBcasts := sanitizeIPv4List(broadcasts, true)

	hostNetMu.Lock()
	hostLocalIPs = cleanLocals
	hostBroadcasts = cleanBcasts
	if strings.TrimSpace(source) != "" {
		hostNetSource = strings.TrimSpace(source)
	}
	hostNetUpdated = time.Now()
	hostNetMu.Unlock()
}

// ResetHostNetInfo clears injected host network addresses (primarily for tests).
func ResetHostNetInfo() {
	hostNetMu.Lock()
	hostLocalIPs = nil
	hostBroadcasts = nil
	hostNetSource = ""
	hostNetUpdated = time.Time{}
	hostNetMu.Unlock()
}

// GetHostNetInfo returns a snapshot of the current host network table.
func GetHostNetInfo() HostNetInfo {
	hostNetMu.RLock()
	locals := append([]string(nil), hostLocalIPs...)
	bcasts := append([]string(nil), hostBroadcasts...)
	src := hostNetSource
	upd := hostNetUpdated
	hostNetMu.RUnlock()

	if locals == nil {
		locals = []string{}
	}
	if bcasts == nil {
		bcasts = []string{}
	}
	return HostNetInfo{
		LocalIPs:    locals,
		Broadcasts:  bcasts,
		AndroidMode: IsAndroidNetlinkRestricted(),
		Source:      src,
		UpdatedAt:   upd,
	}
}

func sanitizeIPv4List(items []string, allowBroadcast bool) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, raw := range items {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		// Strip CIDR suffix if accidentally passed (e.g. "192.168.1.42/24")
		if idx := strings.IndexByte(trimmed, '/'); idx > 0 {
			trimmed = trimmed[:idx]
		}
		ip := net.ParseIP(trimmed)
		if ip == nil {
			continue
		}
		v4 := ip.To4()
		if v4 == nil || v4.IsUnspecified() || v4.IsLoopback() {
			continue
		}
		if !allowBroadcast && v4.Equal(net.IPv4bcast) {
			continue
		}
		s := v4.String()
		if _, dup := seen[s]; !dup {
			seen[s] = struct{}{}
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

// LocalIPv4s returns non-loopback local IPv4 addresses without invoking
// netlink_route_socket on Android.
func LocalIPv4s() []string {
	hostNetMu.RLock()
	injected := append([]string(nil), hostLocalIPs...)
	hostNetMu.RUnlock()

	if IsAndroidNetlinkRestricted() {
		return injected
	}
	if len(injected) > 0 {
		return injected
	}

	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	var out []string
	seen := make(map[string]struct{})
	for _, a := range addrs {
		ipNet, ok := a.(*net.IPNet)
		if !ok || ipNet.IP == nil || ipNet.IP.IsLoopback() {
			continue
		}
		v4 := ipNet.IP.To4()
		if v4 == nil {
			continue
		}
		str := v4.String()
		if _, dup := seen[str]; !dup {
			seen[str] = struct{}{}
			out = append(out, str)
		}
	}
	sort.Strings(out)
	return out
}

// FirstLocalIPv4 returns the primary local IPv4 address for mDNS A records
// without invoking net.Interfaces() on Android.
func FirstLocalIPv4() net.IP {
	hostNetMu.RLock()
	if len(hostLocalIPs) > 0 {
		ip := net.ParseIP(hostLocalIPs[0])
		hostNetMu.RUnlock()
		if ip != nil {
			return ip.To4()
		}
		return nil
	}
	hostNetMu.RUnlock()

	if IsAndroidNetlinkRestricted() {
		return nil
	}

	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			if ipnet, ok := a.(*net.IPNet); ok && ipnet.IP.To4() != nil {
				return ipnet.IP.To4()
			}
		}
	}
	return nil
}

// GetBroadcastTargets returns all UDP targets for local mesh discovery & room broadcasts:
// limited broadcast (255.255.255.255), ZothNet multicast (239.42.69.1), injected Android
// Wi-Fi/P2P subnet broadcast addresses, and (on non-Android OSes only) OS interface subnets.
func GetBroadcastTargets(port int) []*net.UDPAddr {
	if port <= 0 {
		port = DefaultBeaconPort
	}
	seen := make(map[string]struct{})
	var list []*net.UDPAddr
	add := func(ip net.IP) {
		if ip == nil {
			return
		}
		v4 := ip.To4()
		if v4 == nil {
			return
		}
		key := v4.String()
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		list = append(list, &net.UDPAddr{IP: v4, Port: port})
	}

	add(net.IPv4bcast)
	add(net.ParseIP(MulticastGroupIP))

	hostNetMu.RLock()
	injectedBcasts := append([]string(nil), hostBroadcasts...)
	hostNetMu.RUnlock()

	for _, b := range injectedBcasts {
		add(net.ParseIP(b))
	}

	// CRITICAL FOR ANDROID SELINUX: never call net.Interfaces() in Android mode!
	if IsAndroidNetlinkRestricted() {
		return list
	}

	ifaces, err := net.Interfaces()
	if err != nil {
		return list
	}

	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok || ipnet.IP.To4() == nil {
				continue
			}
			ip := ipnet.IP.To4()
			mask := ipnet.Mask
			if len(mask) == 4 {
				bcast := net.IPv4(
					ip[0]|^mask[0],
					ip[1]|^mask[1],
					ip[2]|^mask[2],
					ip[3]|^mask[3],
				)
				add(bcast)
			}
		}
	}
	return list
}
