package discovery

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/1nc0gn30/zothnet/pkg/identity"
)

// Transport constants for nearby Wi-Fi & LAN discovery channels.
const (
	TransportWifiDirect = "wifi_direct"
	TransportMDNS       = "mdns"
	TransportLanUDP     = "lan_udp"
	TransportWifiScan   = "wifi_scan"
)

// MaxBeaconClockSkew is the maximum allowed timestamp drift for signed discovery beacons.
const MaxBeaconClockSkew = 120 * time.Second

// PresenceTXT is the compact Ed25519-signed presence payload carried in Wi-Fi Direct
// DNS-SD TXT records, Android NSD/mDNS TXT records, and loopback beacon endpoints.
type PresenceTXT struct {
	Version     string `json:"v"`
	BoxPubHex   string `json:"id"`
	SignPubHex  string `json:"sp"`
	Fingerprint string `json:"fp"`
	Alias       string `json:"a"`
	Port        int    `json:"p"`
	Timestamp   int64  `json:"ts"`
	Nonce       string `json:"n"`
	Signature   string `json:"sig"`
}

// CanonicalPayload returns the deterministic signing string for PresenceTXT.
func (p *PresenceTXT) CanonicalPayload() string {
	return fmt.Sprintf("ZOTH_TXT_V2|%s|%s|%d|%s|%d|%s",
		strings.ToLower(strings.TrimSpace(p.BoxPubHex)),
		strings.ToLower(strings.TrimSpace(p.SignPubHex)),
		p.Port,
		strings.TrimSpace(p.Alias),
		p.Timestamp,
		strings.ToLower(strings.TrimSpace(p.Nonce)),
	)
}

// ToMap converts the signed presence beacon to DNS-SD TXT key/value attributes.
func (p *PresenceTXT) ToMap() map[string]string {
	return map[string]string{
		"v":   p.Version,
		"id":  p.BoxPubHex,
		"sp":  p.SignPubHex,
		"fp":  p.Fingerprint,
		"a":   p.Alias,
		"p":   strconv.Itoa(p.Port),
		"ts":  strconv.FormatInt(p.Timestamp, 10),
		"n":   p.Nonce,
		"sig": p.Signature,
	}
}

// PresenceTXTFromMap parses DNS-SD/mDNS TXT attributes into a PresenceTXT.
func PresenceTXTFromMap(m map[string]string) *PresenceTXT {
	if len(m) == 0 {
		return nil
	}
	port, _ := strconv.Atoi(strings.TrimSpace(m["p"]))
	ts, _ := strconv.ParseInt(strings.TrimSpace(m["ts"]), 10, 64)
	return &PresenceTXT{
		Version:     strings.TrimSpace(m["v"]),
		BoxPubHex:   strings.ToLower(strings.TrimSpace(m["id"])),
		SignPubHex:  strings.ToLower(strings.TrimSpace(m["sp"])),
		Fingerprint: strings.ToLower(strings.TrimSpace(m["fp"])),
		Alias:       strings.TrimSpace(m["a"]),
		Port:        port,
		Timestamp:   ts,
		Nonce:       strings.ToLower(strings.TrimSpace(m["n"])),
		Signature:   strings.ToLower(strings.TrimSpace(m["sig"])),
	}
}

// SignPresenceTXT constructs a fresh Ed25519-signed presence TXT record for this node.
func SignPresenceTXT(id *identity.Identity, listenPort int) (*PresenceTXT, error) {
	if id == nil || len(id.SignPriv) != ed25519.PrivateKeySize {
		return nil, errors.New("identity signing key unavailable")
	}
	if listenPort <= 0 {
		listenPort = DefaultBeaconPort
	}
	var nonceBytes [8]byte
	if _, err := io.ReadFull(rand.Reader, nonceBytes[:]); err != nil {
		return nil, fmt.Errorf("nonce generation failed: %w", err)
	}
	alias := id.GetAlias()
	if len(alias) > 24 {
		alias = alias[:24]
	}
	txt := &PresenceTXT{
		Version:     "2",
		BoxPubHex:   strings.ToLower(id.BoxPubHex),
		SignPubHex:  strings.ToLower(id.SignPubHex),
		Fingerprint: strings.ToLower(id.Fingerprint()),
		Alias:       alias,
		Port:        listenPort,
		Timestamp:   time.Now().Unix(),
		Nonce:       hex.EncodeToString(nonceBytes[:]),
	}
	sig := ed25519.Sign(id.SignPriv, []byte(txt.CanonicalPayload()))
	txt.Signature = hex.EncodeToString(sig)
	return txt, nil
}

// VerifyPresenceTXT strictly verifies a signed TXT presence beacon's keys,
// fingerprint consistency, timestamp freshness, and Ed25519 signature.
func VerifyPresenceTXT(txt *PresenceTXT, now time.Time, maxSkew time.Duration) error {
	if txt == nil {
		return errors.New("nil presence payload")
	}
	if txt.Version != "" && txt.Version != "2" {
		return fmt.Errorf("unsupported beacon version %q", txt.Version)
	}
	boxBytes, err := hex.DecodeString(strings.TrimSpace(txt.BoxPubHex))
	if err != nil || len(boxBytes) != 32 {
		return errors.New("invalid x25519 box_pub_hex (expected 64 hex chars)")
	}
	signBytes, err := hex.DecodeString(strings.TrimSpace(txt.SignPubHex))
	if err != nil || len(signBytes) != ed25519.PublicKeySize {
		return errors.New("invalid ed25519 sign_pub_hex (expected 64 hex chars)")
	}
	sigBytes, err := hex.DecodeString(strings.TrimSpace(txt.Signature))
	if err != nil || len(sigBytes) != ed25519.SignatureSize {
		return errors.New("invalid ed25519 signature length")
	}
	nonceHex := strings.ToLower(strings.TrimSpace(txt.Nonce))
	if len(nonceHex) < 16 {
		return errors.New("beacon nonce too short (min 16 hex chars)")
	}
	if _, err := hex.DecodeString(nonceHex); err != nil {
		return errors.New("beacon nonce is not valid hex")
	}
	if txt.Timestamp <= 0 {
		return errors.New("missing beacon timestamp")
	}
	if maxSkew <= 0 {
		maxSkew = MaxBeaconClockSkew
	}
	diff := now.Unix() - txt.Timestamp
	if diff < 0 {
		diff = -diff
	}
	if time.Duration(diff)*time.Second > maxSkew {
		return fmt.Errorf("beacon timestamp outside allowed skew (%ds > %ds)", diff, int(maxSkew.Seconds()))
	}

	expectedFP := FingerprintFromBoxPubHex(strings.ToLower(strings.TrimSpace(txt.BoxPubHex)))
	if txt.Fingerprint != "" && !strings.EqualFold(txt.Fingerprint, expectedFP) {
		return errors.New("fingerprint does not match x25519 box public key")
	}

	if !ed25519.Verify(ed25519.PublicKey(signBytes), []byte(txt.CanonicalPayload()), sigBytes) {
		return errors.New("invalid ed25519 beacon signature")
	}
	return nil
}

// FingerprintFromBoxPubHex computes the canonical 16-hex-char SHA-256 fingerprint of a node's BoxPubHex.
func FingerprintFromBoxPubHex(boxPubHex string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(boxPubHex))))
	return hex.EncodeToString(sum[:8])
}

// BeaconReplayGuard protects against replay of captured Ed25519-signed beacons and handshakes.
type BeaconReplayGuard struct {
	mu      sync.Mutex
	seen    map[string]time.Time
	maxSkew time.Duration
	ttl     time.Duration
}

// NewBeaconReplayGuard creates a bounded anti-replay nonce guard.
func NewBeaconReplayGuard(maxSkew time.Duration) *BeaconReplayGuard {
	if maxSkew <= 0 {
		maxSkew = MaxBeaconClockSkew
	}
	return &BeaconReplayGuard{
		seen:    make(map[string]time.Time),
		maxSkew: maxSkew,
		ttl:     maxSkew * 2,
	}
}

// CheckAndRemember validates timestamp freshness and ensures (senderSignPub, nonce) has not been replayed.
func (g *BeaconReplayGuard) CheckAndRemember(signPubHex string, nonceHex string, ts int64, now time.Time) error {
	if ts <= 0 {
		return errors.New("missing timestamp")
	}
	diff := now.Unix() - ts
	if diff < 0 {
		diff = -diff
	}
	if time.Duration(diff)*time.Second > g.maxSkew {
		return fmt.Errorf("stale or future beacon timestamp (drift %ds)", diff)
	}
	normNonce := strings.ToLower(strings.TrimSpace(nonceHex))
	if len(normNonce) < 16 {
		return errors.New("nonce too short")
	}
	key := strings.ToLower(strings.TrimSpace(signPubHex)) + ":" + normNonce

	g.mu.Lock()
	defer g.mu.Unlock()

	// Lazy prune if map grows
	if len(g.seen) > 2048 {
		cutoff := now.Add(-g.ttl)
		for k, seenAt := range g.seen {
			if seenAt.Before(cutoff) {
				delete(g.seen, k)
			}
		}
	}

	if prev, exists := g.seen[key]; exists && now.Sub(prev) < g.ttl {
		return errors.New("replayed beacon nonce detected")
	}
	g.seen[key] = now
	return nil
}

// NearbyPeer represents a nearby Wi-Fi/LAN ZothNet device merged across discovery transports.
type NearbyPeer struct {
	PeerID          string    `json:"peer_id"`
	ShortID         string    `json:"short_id"`
	BoxPubHex            string    `json:"box_pub_hex,omitempty"`
	SignPubHex           string    `json:"sign_pub_hex,omitempty"`
	Fingerprint          string    `json:"fingerprint"`
	SafetyNumber         string    `json:"safety_number,omitempty"`
	PairwiseSafetyNumber string    `json:"pairwise_safety_number,omitempty"`
	Alias                string    `json:"alias"`
	SSID            string    `json:"ssid,omitempty"`
	DeviceAddress   string    `json:"device_address,omitempty"`
	IP              string    `json:"ip,omitempty"`
	Port            int       `json:"port,omitempty"`
	Endpoint        string    `json:"endpoint,omitempty"`
	Transport       string    `json:"transport"`
	Transports      []string  `json:"transports"`
	RSSI            int       `json:"rssi"`
	SignalQuality   int       `json:"signal_quality"`
	FrequencyMHz    int       `json:"frequency_mhz,omitempty"`
	CryptoVerified  bool      `json:"crypto_verified"`
	Trusted         bool      `json:"trusted"`
	HandshakeDone   bool      `json:"handshake_done"`
	CipherSuite     string    `json:"cipher_suite"`
	Connected       bool      `json:"connected"`
	LatencyMs       int64     `json:"latency_ms"`
	LastSeen        time.Time `json:"last_seen"`
	FirstSeen       time.Time `json:"first_seen"`
	BeaconTimestamp int64     `json:"beacon_timestamp,omitempty"`
	BeaconNonce     string    `json:"beacon_nonce,omitempty"`
}

// NearbyInjectRequest is the JSON payload accepted by POST /api/nearby/inject
// from Android's WifiP2pManager / NsdManager / WifiManager bridge or local mDNS.
type NearbyInjectRequest struct {
	PeerID          string `json:"peer_id,omitempty"`
	BoxPubHex       string `json:"box_pub_hex,omitempty"`
	SignPubHex      string `json:"sign_pub_hex,omitempty"`
	Fingerprint     string `json:"fingerprint,omitempty"`
	Alias           string `json:"alias,omitempty"`
	SSID            string `json:"ssid,omitempty"`
	DeviceAddress   string `json:"device_address,omitempty"`
	IP              string `json:"ip,omitempty"`
	Port            int    `json:"port,omitempty"`
	Transport       string `json:"transport"`
	RSSI            int    `json:"rssi,omitempty"`
	FrequencyMHz    int    `json:"frequency_mhz,omitempty"`
	BeaconVersion   string `json:"beacon_version,omitempty"`
	BeaconTimestamp int64  `json:"beacon_timestamp,omitempty"`
	BeaconNonce     string `json:"beacon_nonce,omitempty"`
	BeaconSignature string `json:"beacon_signature,omitempty"`
	// PreVerified is set ONLY internally by Go's UDP signed beacon handler after
	// onion.ParseSignedBeacon + replay guard already verified the 1280B frame.
	PreVerified bool `json:"-"`
}

// NearbySnapshot summarizes the live nearby Wi-Fi mesh radar state.
type NearbySnapshot struct {
	Peers               []NearbyPeer `json:"peers"`
	Count               int          `json:"count"`
	VerifiedCount       int          `json:"verified_count"`
	ConnectedCount      int          `json:"connected_count"`
	VerifiedBeacons     uint64       `json:"verified_beacons"`
	RejectedBeacons     uint64       `json:"rejected_beacons"`
	ReplayDrops         uint64       `json:"replay_drops"`
	ActiveTransports    []string     `json:"active_transports"`
	AndroidBridgeActive bool         `json:"android_bridge_active"`
	AndroidBridgeName   string       `json:"android_bridge_name,omitempty"`
	LocalBeacon         *PresenceTXT `json:"local_beacon,omitempty"`
	UpdatedAt           time.Time    `json:"updated_at"`
}

// P2PCommandQueueResponse is returned to Android ZothNetService by GET /api/nearby/p2p-queue.
type P2PCommandQueueResponse struct {
	ConnectAddresses []string `json:"connect_addresses"`
	ScanRequested    bool     `json:"scan_requested"`
}

// TrustedPeer represents a peer cryptographically pinned via an Ed25519-signed invite URI/QR.
type TrustedPeer struct {
	PeerID               string    `json:"peer_id"`
	ShortID              string    `json:"short_id"`
	BoxPubHex            string    `json:"box_pub_hex"`
	SignPubHex           string    `json:"sign_pub_hex"`
	Alias                string    `json:"alias"`
	Endpoint             string    `json:"endpoint,omitempty"`
	Fingerprint          string    `json:"fingerprint"`
	SafetyNumber         string    `json:"safety_number"`
	PairwiseSafetyNumber string    `json:"pairwise_safety_number,omitempty"`
	PinnedAt             time.Time `json:"pinned_at"`
	VerifiedBy           string    `json:"verified_by"`
}

// NearbyManager maintains the merged registry of nearby Wi-Fi/P2P/mDNS/LAN peers,
// enforces Ed25519 signature + anti-replay checks, and coordinates Android P2P connects.
type NearbyManager struct {
	mu                sync.RWMutex
	localBoxPubHex    string
	peers             map[string]*NearbyPeer // keyed by boxPubHex or "mac:<addr>" or "ip:<ip:port>"
	trusted           map[string]*TrustedPeer // keyed by lowercase boxPubHex
	trustFilePath     string
	replayGuard       *BeaconReplayGuard
	verifiedBeacons   uint64
	rejectedBeacons   uint64
	replayDrops       uint64
	androidBridgeSeen time.Time
	androidBridgeName string
	p2pConnectQueue   []string
	scanRequested     bool
	ttl               time.Duration
}

// NewNearbyManager creates a new NearbyManager for the given local node BoxPubHex.
func NewNearbyManager(localBoxPubHex string) *NearbyManager {
	return &NearbyManager{
		localBoxPubHex: strings.ToLower(strings.TrimSpace(localBoxPubHex)),
		peers:          make(map[string]*NearbyPeer),
		trusted:        make(map[string]*TrustedPeer),
		replayGuard:    NewBeaconReplayGuard(MaxBeaconClockSkew),
		ttl:            5 * time.Minute,
	}
}

// SetTrustStorePath enables persistent disk storage for cryptographically pinned peers.
func (m *NearbyManager) SetTrustStorePath(path string) {
	if strings.TrimSpace(path) == "" {
		return
	}
	m.mu.Lock()
	m.trustFilePath = path
	m.mu.Unlock()
	m.loadTrustedFromDisk()
}

// PinTrustedPeer cryptographically pins a verified peer and persists it to disk.
func (m *NearbyManager) PinTrustedPeer(tp TrustedPeer) TrustedPeer {
	key := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(tp.BoxPubHex), "zoth:"))
	if key == "" {
		return tp
	}
	tp.BoxPubHex = key
	if tp.PeerID == "" {
		tp.PeerID = "zoth:" + key
	}
	if tp.ShortID == "" && len(key) >= 12 {
		tp.ShortID = "zoth:" + key[:6] + ".." + key[len(key)-4:]
	}
	if tp.Fingerprint == "" {
		tp.Fingerprint = FingerprintFromBoxPubHex(key)
	}
	if tp.PinnedAt.IsZero() {
		tp.PinnedAt = time.Now().UTC()
	}
	if tp.VerifiedBy == "" {
		tp.VerifiedBy = "ed25519_signed_invite"
	}

	m.mu.Lock()
	cp := tp
	m.trusted[key] = &cp
	if existing, ok := m.peers[key]; ok {
		existing.Trusted = true
		existing.CryptoVerified = true
	}
	m.saveTrustedLocked()
	m.mu.Unlock()
	return cp
}

// IsTrusted reports whether the given BoxPubHex or zoth:<hex> peer ID is cryptographically pinned.
func (m *NearbyManager) IsTrusted(peerIDOrHex string) bool {
	key := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(peerIDOrHex), "zoth:"))
	if key == "" {
		return false
	}
	m.mu.RLock()
	_, ok := m.trusted[key]
	m.mu.RUnlock()
	return ok
}

// ListTrustedPeers returns all cryptographically pinned peers sorted newest-first.
func (m *NearbyManager) ListTrustedPeers() []TrustedPeer {
	m.mu.RLock()
	out := make([]TrustedPeer, 0, len(m.trusted))
	for _, tp := range m.trusted {
		out = append(out, *tp)
	}
	m.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool {
		if !out[i].PinnedAt.Equal(out[j].PinnedAt) {
			return out[i].PinnedAt.After(out[j].PinnedAt)
		}
		return out[i].BoxPubHex < out[j].BoxPubHex
	})
	return out
}

func (m *NearbyManager) loadTrustedFromDisk() {
	m.mu.RLock()
	path := m.trustFilePath
	m.mu.RUnlock()
	if path == "" {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil || len(data) == 0 {
		return
	}
	var list []TrustedPeer
	if err := json.Unmarshal(data, &list); err != nil {
		return
	}
	m.mu.Lock()
	for i := range list {
		k := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(list[i].BoxPubHex), "zoth:"))
		if k == "" {
			continue
		}
		cp := list[i]
		cp.BoxPubHex = k
		m.trusted[k] = &cp
	}
	m.mu.Unlock()
}

func (m *NearbyManager) saveTrustedLocked() {
	if m.trustFilePath == "" {
		return
	}
	list := make([]TrustedPeer, 0, len(m.trusted))
	for _, tp := range m.trusted {
		list = append(list, *tp)
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(m.trustFilePath), 0700)
	tmp := m.trustFilePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err == nil {
		_ = os.Rename(tmp, m.trustFilePath)
	}
}

// CheckBeaconReplay validates timestamp & nonce uniqueness for 1280B UDP signed beacons.
func (m *NearbyManager) CheckBeaconReplay(signPubHex string, nonceHex string, ts int64) error {
	err := m.replayGuard.CheckAndRemember(signPubHex, nonceHex, ts, time.Now())
	if err != nil {
		m.mu.Lock()
		m.rejectedBeacons++
		if strings.Contains(err.Error(), "replay") {
			m.replayDrops++
		}
		m.mu.Unlock()
		return err
	}
	return nil
}

// RecordRejectedBeacon increments the rejected/tampered beacon counter.
func (m *NearbyManager) RecordRejectedBeacon() {
	m.mu.Lock()
	m.rejectedBeacons++
	m.mu.Unlock()
}

// MarkAndroidBridgeHeartbeat records activity from the Android native Wi-Fi bridge.
func (m *NearbyManager) MarkAndroidBridgeHeartbeat(bridgeName string) {
	m.mu.Lock()
	m.androidBridgeSeen = time.Now()
	if strings.TrimSpace(bridgeName) != "" {
		m.androidBridgeName = strings.TrimSpace(bridgeName)
	}
	m.mu.Unlock()
}

// NormalizeTransport sanitizes discovery transport tags.
func NormalizeTransport(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "wifi_direct", "wifi-direct", "p2p", "wifip2p":
		return TransportWifiDirect
	case "mdns", "nsd", "dns-sd", "dnssd", "bonjour":
		return TransportMDNS
	case "wifi_scan", "wifi-scan", "scan", "wifi":
		return TransportWifiScan
	case "lan_udp", "lan-udp", "udp", "lan", "broadcast", "multicast":
		return TransportLanUDP
	default:
		return TransportLanUDP
	}
}

// RSSIToQuality maps Wi-Fi RSSI in dBm (-100..-30) to 0..100%.
func RSSIToQuality(rssi int) int {
	if rssi == 0 {
		return 0
	}
	if rssi >= -45 {
		return 100
	}
	if rssi <= -95 {
		return 5
	}
	return int(float64(rssi+95) / 50.0 * 95.0) + 5
}

// Ingest validates and merges a discovered nearby Wi-Fi/P2P/mDNS/LAN peer.
// If Ed25519 signature fields are provided, they MUST pass strict cryptographic
// verification and timestamp/nonce anti-replay checks; forged/tampered beacons are rejected.
func (m *NearbyManager) Ingest(req NearbyInjectRequest) (*NearbyPeer, error) {
	now := time.Now()
	transport := NormalizeTransport(req.Transport)

	boxHex := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(req.BoxPubHex), "zoth:"))
	if boxHex == "" && strings.HasPrefix(strings.ToLower(strings.TrimSpace(req.PeerID)), "zoth:") {
		cand := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(req.PeerID), "zoth:"))
		if len(cand) == 64 {
			if _, err := hex.DecodeString(cand); err == nil {
				boxHex = cand
			}
		}
	}

	// Never ingest ourselves
	if boxHex != "" && m.localBoxPubHex != "" && boxHex == m.localBoxPubHex {
		return nil, errors.New("ignoring self discovery beacon")
	}

	signHex := strings.ToLower(strings.TrimSpace(req.SignPubHex))
	sigHex := strings.ToLower(strings.TrimSpace(req.BeaconSignature))
	nonceHex := strings.ToLower(strings.TrimSpace(req.BeaconNonce))
	ipStr := strings.TrimSpace(req.IP)
	if ipStr != "" {
		if parsed := net.ParseIP(ipStr); parsed == nil {
			return nil, fmt.Errorf("invalid ip address %q", ipStr)
		}
	}

	cryptoVerified := false
	if req.PreVerified {
		cryptoVerified = true
	} else if sigHex != "" || signHex != "" {
		// Cryptographic fields supplied -> strictly verify Ed25519 + timestamp + anti-replay!
		txt := &PresenceTXT{
			Version:     req.BeaconVersion,
			BoxPubHex:   boxHex,
			SignPubHex:  signHex,
			Fingerprint: strings.ToLower(strings.TrimSpace(req.Fingerprint)),
			Alias:       strings.TrimSpace(req.Alias),
			Port:        req.Port,
			Timestamp:   req.BeaconTimestamp,
			Nonce:       nonceHex,
			Signature:   sigHex,
		}
		if txt.Port <= 0 {
			txt.Port = DefaultBeaconPort
		}
		if err := VerifyPresenceTXT(txt, now, MaxBeaconClockSkew); err != nil {
			m.RecordRejectedBeacon()
			return nil, fmt.Errorf("beacon signature rejected: %w", err)
		}
		if err := m.CheckBeaconReplay(signHex, nonceHex, req.BeaconTimestamp); err != nil {
			return nil, err
		}
		cryptoVerified = true
	} else if boxHex != "" && len(boxHex) != 64 {
		return nil, errors.New("box_pub_hex must be 64 hex chars when provided")
	}

	// Determine canonical merge key
	devAddr := strings.ToLower(strings.TrimSpace(req.DeviceAddress))
	port := req.Port
	if port <= 0 && ipStr != "" {
		port = DefaultBeaconPort
	}
	endpoint := ""
	if ipStr != "" && port > 0 {
		endpoint = net.JoinHostPort(ipStr, strconv.Itoa(port))
	}

	mergeKey := ""
	if boxHex != "" {
		mergeKey = boxHex
	} else if devAddr != "" {
		mergeKey = "mac:" + devAddr
	} else if endpoint != "" {
		mergeKey = "ep:" + endpoint
	} else if strings.TrimSpace(req.SSID) != "" {
		mergeKey = "ssid:" + strings.ToLower(strings.TrimSpace(req.SSID))
	} else {
		return nil, errors.New("nearby peer must include box_pub_hex, device_address, ip, or ssid")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if cryptoVerified {
		m.verifiedBeacons++
	}

	// If a scan-only MAC/endpoint entry already exists and we now have a real boxHex,
	// upgrade and merge it seamlessly instead of creating a duplicate card!
	var existing *NearbyPeer
	if boxHex != "" {
		existing = m.peers[boxHex]
		if existing == nil && devAddr != "" {
			if prev, ok := m.peers["mac:"+devAddr]; ok {
				existing = prev
				delete(m.peers, "mac:"+devAddr)
			}
		}
		if existing == nil && endpoint != "" {
			if prev, ok := m.peers["ep:"+endpoint]; ok {
				existing = prev
				delete(m.peers, "ep:"+endpoint)
			}
		}
	} else {
		existing = m.peers[mergeKey]
		// If we already have a verified BoxPub entry with this MAC or endpoint, update its RSSI/transport!
		if existing == nil {
			for _, p := range m.peers {
				if (devAddr != "" && strings.EqualFold(p.DeviceAddress, devAddr)) ||
					(endpoint != "" && p.Endpoint == endpoint) {
					existing = p
					mergeKey = peerStorageKey(p)
					break
				}
			}
		}
	}

	alias := strings.TrimSpace(req.Alias)
	if alias != "" && identity.IsHardwareLeakingAlias(alias) && boxHex != "" {
		// Shield hardware-leaking names if discovered on non-cloaked P2P device name
		alias = "Nearby-" + strings.ToUpper(boxHex[:6])
	}
	if alias == "" {
		if req.SSID != "" {
			alias = strings.TrimSpace(req.SSID)
		} else if boxHex != "" {
			alias = "Peer-" + strings.ToUpper(boxHex[:6])
		} else if devAddr != "" {
			alias = "WiFi-" + strings.ToUpper(strings.ReplaceAll(devAddr, ":", ""))
		} else {
			alias = "Nearby-Node"
		}
	}

	fp := strings.ToLower(strings.TrimSpace(req.Fingerprint))
	if boxHex != "" {
		fp = FingerprintFromBoxPubHex(boxHex)
	} else if fp == "" {
		sum := sha256.Sum256([]byte(mergeKey))
		fp = hex.EncodeToString(sum[:8])
	}

	if existing == nil {
		peerID := "wifi:" + fp
		shortID := "wifi:" + fp[:8]
		if boxHex != "" {
			peerID = "zoth:" + boxHex
			shortID = "zoth:" + boxHex[:6] + ".." + boxHex[len(boxHex)-4:]
		}
		cipherSuite := "Pending X25519 Handshake"
		if cryptoVerified {
			cipherSuite = "X25519+Ed25519+ChaCha20-Poly1305"
		}
		p := &NearbyPeer{
			PeerID:          peerID,
			ShortID:         shortID,
			BoxPubHex:       boxHex,
			SignPubHex:      signHex,
			Fingerprint:     fp,
			Alias:           alias,
			SSID:            strings.TrimSpace(req.SSID),
			DeviceAddress:   devAddr,
			IP:              ipStr,
			Port:            port,
			Endpoint:        endpoint,
			Transport:       transport,
			Transports:      []string{transport},
			RSSI:            req.RSSI,
			SignalQuality:   RSSIToQuality(req.RSSI),
			FrequencyMHz:    req.FrequencyMHz,
			CryptoVerified:  cryptoVerified,
			Trusted:         boxHex != "" && m.trusted[boxHex] != nil,
			CipherSuite:     cipherSuite,
			LastSeen:        now,
			FirstSeen:       now,
			BeaconTimestamp: req.BeaconTimestamp,
			BeaconNonce:     nonceHex,
		}
		m.peers[mergeKey] = p
		cp := *p
		return &cp, nil
	}

	// Merge updates into existing peer
	if boxHex != "" {
		existing.BoxPubHex = boxHex
		existing.PeerID = "zoth:" + boxHex
		existing.ShortID = "zoth:" + boxHex[:6] + ".." + boxHex[len(boxHex)-4:]
		existing.Fingerprint = FingerprintFromBoxPubHex(boxHex)
		m.peers[boxHex] = existing
	}
	if signHex != "" {
		existing.SignPubHex = signHex
	}
	if alias != "" && (cryptoVerified || existing.Alias == "" || strings.HasPrefix(existing.Alias, "WiFi-")) {
		existing.Alias = alias
	}
	if strings.TrimSpace(req.SSID) != "" {
		existing.SSID = strings.TrimSpace(req.SSID)
	}
	if devAddr != "" {
		existing.DeviceAddress = devAddr
	}
	if ipStr != "" {
		existing.IP = ipStr
		if port > 0 {
			existing.Port = port
			existing.Endpoint = endpoint
		}
	}
	if req.RSSI != 0 {
		existing.RSSI = req.RSSI
		existing.SignalQuality = RSSIToQuality(req.RSSI)
	}
	if req.FrequencyMHz > 0 {
		existing.FrequencyMHz = req.FrequencyMHz
	}
	if cryptoVerified {
		existing.CryptoVerified = true
		if !existing.HandshakeDone {
			existing.CipherSuite = "X25519+Ed25519+ChaCha20-Poly1305"
		}
	}
	if req.BeaconTimestamp > 0 {
		existing.BeaconTimestamp = req.BeaconTimestamp
	}
	if nonceHex != "" {
		existing.BeaconNonce = nonceHex
	}
	existing.Transport = preferTransport(existing.Transport, transport)
	existing.Transports = addUniqueString(existing.Transports, transport)
	existing.LastSeen = now

	cp := *existing
	return &cp, nil
}

func peerStorageKey(p *NearbyPeer) string {
	if p.BoxPubHex != "" {
		return p.BoxPubHex
	}
	if p.DeviceAddress != "" {
		return "mac:" + p.DeviceAddress
	}
	if p.Endpoint != "" {
		return "ep:" + p.Endpoint
	}
	return "ssid:" + strings.ToLower(p.SSID)
}

func preferTransport(cur, incoming string) string {
	rank := map[string]int{
		TransportWifiDirect: 4,
		TransportMDNS:       3,
		TransportLanUDP:     2,
		TransportWifiScan:   1,
	}
	if rank[incoming] >= rank[cur] {
		return incoming
	}
	return cur
}

func addUniqueString(list []string, item string) []string {
	for _, s := range list {
		if s == item {
			return list
		}
	}
	return append(list, item)
}

// MarkHandshakeComplete upgrades a nearby peer record after forward-secret X25519+Ed25519 handshake completes.
func (m *NearbyManager) MarkHandshakeComplete(boxPubHex string, endpoint string, latencyMs int64) {
	key := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(boxPubHex), "zoth:"))
	if key == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.peers[key]; ok {
		p.CryptoVerified = true
		p.HandshakeDone = true
		p.Connected = true
		p.CipherSuite = "X25519-Ephemeral+Ed25519+ChaCha20-Poly1305"
		if endpoint != "" {
			p.Endpoint = endpoint
			if host, portStr, err := net.SplitHostPort(endpoint); err == nil {
				p.IP = host
				if prt, err := strconv.Atoi(portStr); err == nil {
					p.Port = prt
				}
			}
		}
		if latencyMs >= 0 {
			p.LatencyMs = latencyMs
		}
		p.LastSeen = time.Now()
	}
}

// SyncMeshConnection marks connected/latency state from active mesh PeerSessions.
func (m *NearbyManager) SyncMeshConnection(boxPubHex string, connected bool, latencyMs int64, handshakeDone bool) {
	key := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(boxPubHex), "zoth:"))
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.peers[key]; ok {
		p.Connected = connected
		if latencyMs >= 0 {
			p.LatencyMs = latencyMs
		}
		if handshakeDone {
			p.HandshakeDone = true
			p.CryptoVerified = true
			p.CipherSuite = "X25519-Ephemeral+Ed25519+ChaCha20-Poly1305"
		}
	}
}

// Get returns a nearby peer by peer_id, box_pub_hex, device_address, or endpoint.
func (m *NearbyManager) Get(identifier string) (*NearbyPeer, bool) {
	needle := strings.ToLower(strings.TrimSpace(identifier))
	cleanHex := strings.TrimPrefix(needle, "zoth:")
	m.mu.RLock()
	defer m.mu.RUnlock()

	if p, ok := m.peers[cleanHex]; ok {
		cp := *p
		return &cp, true
	}
	for _, p := range m.peers {
		if strings.EqualFold(p.PeerID, needle) ||
			strings.EqualFold(p.BoxPubHex, cleanHex) ||
			strings.EqualFold(p.DeviceAddress, needle) ||
			strings.EqualFold(p.Endpoint, needle) ||
			strings.EqualFold(p.Fingerprint, needle) {
			cp := *p
			return &cp, true
		}
	}
	return nil, false
}

// EnqueueP2PConnect queues a Wi-Fi Direct MAC address for Android ZothNetService to connect.
func (m *NearbyManager) EnqueueP2PConnect(deviceAddress string) {
	addr := strings.TrimSpace(deviceAddress)
	if addr == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, existing := range m.p2pConnectQueue {
		if strings.EqualFold(existing, addr) {
			return
		}
	}
	m.p2pConnectQueue = append(m.p2pConnectQueue, addr)
}

// RequestScan flags an immediate scan request for Android's Wi-Fi Direct / NSD / Wi-Fi scanner.
func (m *NearbyManager) RequestScan() {
	m.mu.Lock()
	m.scanRequested = true
	m.mu.Unlock()
}

// DrainP2PCommands atomically returns and clears pending Android P2P connect/scan commands.
func (m *NearbyManager) DrainP2PCommands() P2PCommandQueueResponse {
	m.mu.Lock()
	defer m.mu.Unlock()
	addrs := make([]string, len(m.p2pConnectQueue))
	copy(addrs, m.p2pConnectQueue)
	m.p2pConnectQueue = nil
	scan := m.scanRequested
	m.scanRequested = false
	m.androidBridgeSeen = time.Now()
	return P2PCommandQueueResponse{
		ConnectAddresses: addrs,
		ScanRequested:    scan,
	}
}

// Snapshot returns the sorted list of live nearby peers and discovery metrics.
func (m *NearbyManager) Snapshot(localBeacon *PresenceTXT) NearbySnapshot {
	now := time.Now()
	m.mu.Lock()
	// Prune stale peers older than TTL
	for k, p := range m.peers {
		if now.Sub(p.LastSeen) > m.ttl {
			delete(m.peers, k)
		}
	}

	list := make([]NearbyPeer, 0, len(m.peers))
	verifiedCount := 0
	connectedCount := 0
	transportsSet := map[string]bool{
		TransportLanUDP: true,
		TransportMDNS:   true,
	}
	androidActive := !m.androidBridgeSeen.IsZero() && now.Sub(m.androidBridgeSeen) < 60*time.Second
	if androidActive {
		transportsSet[TransportWifiDirect] = true
		transportsSet[TransportWifiScan] = true
	}

	for _, p := range m.peers {
		cp := *p
		if cp.BoxPubHex != "" && m.trusted[cp.BoxPubHex] != nil {
			cp.Trusted = true
		}
		cp.Transports = append([]string(nil), p.Transports...)
		list = append(list, cp)
		if p.CryptoVerified {
			verifiedCount++
		}
		if p.Connected {
			connectedCount++
		}
		for _, tr := range p.Transports {
			transportsSet[tr] = true
		}
	}

	verifiedBeacons := m.verifiedBeacons
	rejectedBeacons := m.rejectedBeacons
	replayDrops := m.replayDrops
	bridgeName := m.androidBridgeName
	m.mu.Unlock()

	sort.Slice(list, func(i, j int) bool {
		if list[i].CryptoVerified != list[j].CryptoVerified {
			return list[i].CryptoVerified
		}
		if list[i].Connected != list[j].Connected {
			return list[i].Connected
		}
		if list[i].SignalQuality != list[j].SignalQuality {
			return list[i].SignalQuality > list[j].SignalQuality
		}
		return list[i].LastSeen.After(list[j].LastSeen)
	})

	activeTransports := make([]string, 0, len(transportsSet))
	for _, tr := range []string{TransportWifiDirect, TransportMDNS, TransportLanUDP, TransportWifiScan} {
		if transportsSet[tr] {
			activeTransports = append(activeTransports, tr)
		}
	}

	return NearbySnapshot{
		Peers:               list,
		Count:               len(list),
		VerifiedCount:       verifiedCount,
		ConnectedCount:      connectedCount,
		VerifiedBeacons:     verifiedBeacons,
		RejectedBeacons:     rejectedBeacons,
		ReplayDrops:         replayDrops,
		ActiveTransports:    activeTransports,
		AndroidBridgeActive: androidActive,
		AndroidBridgeName:   bridgeName,
		LocalBeacon:         localBeacon,
		UpdatedAt:           now,
	}
}
