package mesh

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/1nc0gn30/zothnet/pkg/crypto"
	"github.com/1nc0gn30/zothnet/pkg/discovery"
	"github.com/1nc0gn30/zothnet/pkg/identity"
	"github.com/1nc0gn30/zothnet/pkg/onion"
)

const (
	defaultNearbyRoomName = "nearby"
	maxRoomMessages       = 200
	roomMsgMaxSkew        = 5 * time.Minute
)

// RoomMessage represents one AEAD-encrypted and Ed25519-signed local group room message.
type RoomMessage struct {
	ID           string `json:"id"`
	Room         string `json:"room"`
	SenderID     string `json:"sender_id"`
	ShortID      string `json:"short_id"`
	SignPubHex   string `json:"sign_pub_hex"`
	SenderAlias  string `json:"sender_alias"`
	Content      string `json:"content"`
	Timestamp    int64  `json:"timestamp"`
	Dir          string `json:"dir"` // "in" or "out"
	Cipher       string `json:"cipher"`
	AEADVerified bool   `json:"aead_verified"`
	SigVerified  bool   `json:"sig_verified"`
	Trusted      bool   `json:"trusted"`
	FrameBytes   int    `json:"frame_bytes"`
}

// RoomSnapshot summarizes the active encrypted nearby group channel state.
type RoomSnapshot struct {
	Room                string        `json:"room"`
	HasCustomPassphrase bool          `json:"has_custom_passphrase"`
	RoomKeyFingerprint  string        `json:"room_key_fingerprint"`
	Cipher              string        `json:"cipher"`
	Messages            []RoomMessage `json:"messages"`
	Count               int           `json:"count"`
	VerifiedReceived    uint64        `json:"verified_received"`
	RejectedFrames      uint64        `json:"rejected_frames"`
}

// RoomEngine manages the AEAD-encrypted + Ed25519-signed nearby local broadcast room.
type RoomEngine struct {
	mu               sync.RWMutex
	filePath         string
	roomName         string
	passphrase       string
	roomKey          [32]byte
	roomTag          [8]byte
	messages         []RoomMessage
	seenIDs          map[string]time.Time
	verifiedReceived uint64
	rejectedFrames   uint64
}

// NewRoomEngine creates a local encrypted mesh room engine (default room: "nearby").
func NewRoomEngine(filePath string) *RoomEngine {
	key, tag, _ := crypto.DeriveRoomKey(defaultNearbyRoomName, crypto.DefaultNearbyRoomPassphrase)
	re := &RoomEngine{
		filePath:   filePath,
		roomName:   defaultNearbyRoomName,
		passphrase: "",
		roomKey:    key,
		roomTag:    tag,
		messages:   make([]RoomMessage, 0, 32),
		seenIDs:    make(map[string]time.Time),
	}
	if filePath != "" {
		re.loadFromDisk()
	}
	return re
}

// Configure updates the active room name and/or optional shared passphrase.
func (re *RoomEngine) Configure(roomName string, passphrase string) (string, string) {
	rn := sanitizeRoomName(roomName)
	pass := strings.TrimSpace(passphrase)
	key, tag, _ := crypto.DeriveRoomKey(rn, pass)

	re.mu.Lock()
	re.roomName = rn
	re.passphrase = pass
	re.roomKey = key
	re.roomTag = tag
	re.mu.Unlock()

	return rn, roomKeyFingerprint(key)
}

func sanitizeRoomName(raw string) string {
	s := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "#")))
	if s == "" {
		return defaultNearbyRoomName
	}
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
		if b.Len() >= 24 {
			break
		}
	}
	if b.Len() == 0 {
		return defaultNearbyRoomName
	}
	return b.String()
}

func roomKeyFingerprint(key [32]byte) string {
	sum := sha256.Sum256(append([]byte("ZOTH_ROOM_FP_V1:"), key[:]...))
	return hex.EncodeToString(sum[:8])
}

// ActiveConfig returns the current room name, passphrase, key, and tag.
func (re *RoomEngine) ActiveConfig() (room string, passphrase string, key [32]byte, tag [8]byte) {
	re.mu.RLock()
	defer re.mu.RUnlock()
	return re.roomName, re.passphrase, re.roomKey, re.roomTag
}

// Snapshot returns the current room state and decrypted, verified message log.
func (re *RoomEngine) Snapshot(isTrusted func(boxPubHex string) bool) RoomSnapshot {
	re.mu.RLock()
	room := re.roomName
	custom := re.passphrase != ""
	key := re.roomKey
	verified := re.verifiedReceived
	rejected := re.rejectedFrames
	msgs := make([]RoomMessage, 0, len(re.messages))
	for _, m := range re.messages {
		if m.Room != room {
			continue
		}
		cp := m
		if isTrusted != nil && cp.SenderID != "" {
			if isTrusted(identity.CleanNodeID(cp.SenderID)) {
				cp.Trusted = true
			}
		}
		msgs = append(msgs, cp)
	}
	re.mu.RUnlock()

	return RoomSnapshot{
		Room:                room,
		HasCustomPassphrase: custom,
		RoomKeyFingerprint:  roomKeyFingerprint(key),
		Cipher:              "ChaCha20-Poly1305-AEAD + Ed25519",
		Messages:            msgs,
		Count:               len(msgs),
		VerifiedReceived:    verified,
		RejectedFrames:      rejected,
	}
}

func (re *RoomEngine) recordMessage(msg RoomMessage) bool {
	re.mu.Lock()
	defer re.mu.Unlock()
	now := time.Now()
	if _, dup := re.seenIDs[msg.ID]; dup {
		return false
	}
	if len(re.seenIDs) > 2048 {
		cutoff := now.Add(-15 * time.Minute)
		for k, ts := range re.seenIDs {
			if ts.Before(cutoff) {
				delete(re.seenIDs, k)
			}
		}
	}
	re.seenIDs[msg.ID] = now
	re.messages = append(re.messages, msg)
	if len(re.messages) > maxRoomMessages {
		re.messages = re.messages[len(re.messages)-maxRoomMessages:]
	}
	if msg.Dir == "in" {
		re.verifiedReceived++
	}
	re.saveLocked()
	return true
}

func (re *RoomEngine) recordRejection() {
	re.mu.Lock()
	re.rejectedFrames++
	re.mu.Unlock()
}

func (re *RoomEngine) loadFromDisk() {
	data, err := os.ReadFile(re.filePath)
	if err != nil || len(data) == 0 {
		return
	}
	var msgs []RoomMessage
	if err := json.Unmarshal(data, &msgs); err != nil {
		return
	}
	re.mu.Lock()
	now := time.Now()
	for _, m := range msgs {
		if m.ID == "" {
			continue
		}
		re.messages = append(re.messages, m)
		re.seenIDs[m.ID] = now
	}
	if len(re.messages) > maxRoomMessages {
		re.messages = re.messages[len(re.messages)-maxRoomMessages:]
	}
	re.mu.Unlock()
}

func (re *RoomEngine) saveLocked() {
	if re.filePath == "" {
		return
	}
	data, err := json.Marshal(re.messages)
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(re.filePath), 0700)
	tmp := re.filePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err == nil {
		_ = os.Rename(tmp, re.filePath)
	}
}

// Room returns the node's Nearby Encrypted Mesh Room engine.
func (n *Node) Room() *RoomEngine {
	return n.room
}

// GetRoomSnapshot returns the verified local encrypted group channel snapshot.
func (n *Node) GetRoomSnapshot() RoomSnapshot {
	if n.room == nil {
		return RoomSnapshot{Room: defaultNearbyRoomName, Messages: []RoomMessage{}}
	}
	return n.room.Snapshot(func(boxPubHex string) bool {
		return n.nearby != nil && n.nearby.IsTrusted(boxPubHex)
	})
}

// SendRoomMessage encrypts (ChaCha20-Poly1305 AEAD) and Ed25519-signs a group message
// into a constant 1,280-byte frame and broadcasts it across local Wi-Fi/P2P subnets,
// multicast 239.42.69.1, and all known nearby/connected mesh peers.
func (n *Node) SendRoomMessage(room string, passphrase string, content string) (RoomMessage, int, error) {
	if n.ID == nil || n.room == nil {
		return RoomMessage{}, 0, errors.New("room engine unavailable")
	}
	body := strings.TrimSpace(content)
	if body == "" {
		return RoomMessage{}, 0, errors.New("room message cannot be empty")
	}
	if len(body) > 850 {
		return RoomMessage{}, 0, errors.New("room message exceeds 850 byte limit for 1280B constant MTU")
	}

	activeRoom, activePass, roomKey, roomTag := n.room.ActiveConfig()
	targetRoom := activeRoom
	targetPass := activePass
	if strings.TrimSpace(room) != "" {
		targetRoom = sanitizeRoomName(room)
	}
	if passphrase != "" {
		targetPass = strings.TrimSpace(passphrase)
	}
	if targetRoom != activeRoom || targetPass != activePass {
		n.room.Configure(targetRoom, targetPass)
		_, _, roomKey, roomTag = n.room.ActiveConfig()
	}

	tsMs := time.Now().UnixMilli()
	pkt, msgID, err := onion.EncodeRoomBroadcast(
		n.ID.SignPriv,
		n.ID.BoxPub,
		roomKey,
		roomTag,
		n.ID.GetAlias(),
		targetRoom,
		body,
		tsMs,
		[16]byte{},
	)
	if err != nil {
		return RoomMessage{}, 0, err
	}

	msg := RoomMessage{
		ID:           "rm_" + hex.EncodeToString(msgID[:]),
		Room:         targetRoom,
		SenderID:     n.ID.NodeID(),
		ShortID:      n.ID.ShortID(),
		SignPubHex:   n.ID.SignPubHex,
		SenderAlias:  n.ID.GetAlias(),
		Content:      body,
		Timestamp:    tsMs,
		Dir:          "out",
		Cipher:       "ChaCha20-Poly1305-AEAD + Ed25519",
		AEADVerified: true,
		SigVerified:  true,
		Trusted:      true,
		FrameBytes:   onion.PacketSize,
	}
	n.room.recordMessage(msg)

	// Fan out encrypted 1,280B frame to LAN/Wi-Fi broadcast + multicast + known peers
	sent := n.dispatchRoomFrame(pkt)
	return msg, sent, nil
}

func (n *Node) dispatchRoomFrame(pkt onion.RawPacket) int {
	if n.conn == nil {
		return 0
	}
	seen := make(map[string]struct{})
	targets := make([]*net.UDPAddr, 0, 16)
	addTarget := func(addr *net.UDPAddr) {
		if addr == nil || addr.IP == nil || addr.Port <= 0 {
			return
		}
		k := addr.String()
		if _, dup := seen[k]; dup {
			return
		}
		seen[k] = struct{}{}
		targets = append(targets, addr)
	}

	// 1. Android-safe broadcast & multicast targets (255.255.255.255, 239.42.69.1, Wi-Fi/P2P subnets)
	for _, t := range discovery.GetBroadcastTargets(n.ListenUDP) {
		addTarget(t)
	}

	// 2. All active mesh peers (critical when routers block broadcast or peers use non-default ports)
	n.peersMu.RLock()
	for _, sess := range n.peers {
		if sess != nil && sess.RemoteAddr != nil {
			cp := *sess.RemoteAddr
			addTarget(&cp)
		}
	}
	n.peersMu.RUnlock()

	// 3. All nearby discovered peers with IP:Port
	if n.nearby != nil {
		snap := n.nearby.Snapshot(nil)
		for _, p := range snap.Peers {
			if p.IP != "" && p.Port > 0 {
				if ua, err := net.ResolveUDPAddr("udp4", net.JoinHostPort(p.IP, strconv.Itoa(p.Port))); err == nil {
					addTarget(ua)
				}
			}
		}
	}

	sent := 0
	for _, target := range targets {
		if _, err := n.conn.WriteToUDP(pkt[:], target); err == nil {
			sent++
			atomic.AddUint64(&n.Stats.PacketsSent, 1)
			atomic.AddUint64(&n.Stats.BytesSent, onion.PacketSize)
		}
	}
	return sent
}

func (n *Node) handleRoomBroadcast(frame onion.RawPacket, remoteAddr *net.UDPAddr) {
	if n.room == nil || n.ID == nil {
		return
	}
	activeRoom, _, roomKey, roomTag := n.room.ActiveConfig()
	payload, err := onion.DecodeRoomBroadcast(frame, roomKey, roomTag)
	if err != nil {
		// Also attempt default nearby room key if user switched rooms
		if activeRoom != defaultNearbyRoomName {
			defKey, defTag, _ := crypto.DeriveRoomKey(defaultNearbyRoomName, crypto.DefaultNearbyRoomPassphrase)
			if p2, err2 := onion.DecodeRoomBroadcast(frame, defKey, defTag); err2 == nil {
				payload = p2
				err = nil
			}
		}
	}
	if err != nil {
		n.room.recordRejection()
		return
	}

	// Ignore our own echoed multicast/broadcast frame
	if payload.BoxPub == n.ID.BoxPub {
		return
	}

	// Anti-replay timestamp window check
	nowMs := time.Now().UnixMilli()
	diffMs := nowMs - payload.Timestamp
	if diffMs < 0 {
		diffMs = -diffMs
	}
	if time.Duration(diffMs)*time.Millisecond > roomMsgMaxSkew {
		n.room.recordRejection()
		return
	}

	boxHex := hex.EncodeToString(payload.BoxPub[:])
	signHex := hex.EncodeToString(payload.SignPub[:])
	alias := strings.TrimSpace(payload.Alias)
	if alias == "" || identity.IsHardwareLeakingAlias(alias) {
		alias = "Nearby-" + strings.ToUpper(boxHex[:6])
	}
	trusted := n.nearby != nil && n.nearby.IsTrusted(boxHex)

	msg := RoomMessage{
		ID:           "rm_" + hex.EncodeToString(payload.MsgID[:]),
		Room:         sanitizeRoomName(payload.Room),
		SenderID:     "zoth:" + boxHex,
		ShortID:      "zoth:" + boxHex[:6] + ".." + boxHex[len(boxHex)-4:],
		SignPubHex:   signHex,
		SenderAlias:  alias,
		Content:      payload.Body,
		Timestamp:    payload.Timestamp,
		Dir:          "in",
		Cipher:       "ChaCha20-Poly1305-AEAD + Ed25519",
		AEADVerified: true,
		SigVerified:  true,
		Trusted:      trusted,
		FrameBytes:   onion.PacketSize,
	}

	if !n.room.recordMessage(msg) {
		return // Duplicate frame already processed
	}

	// Also auto-surface verified room sender in Nearby Radar if remoteAddr is known
	if n.nearby != nil && remoteAddr != nil && remoteAddr.IP != nil {
		_, _ = n.nearby.Ingest(discovery.NearbyInjectRequest{
			PeerID:      "zoth:" + boxHex,
			BoxPubHex:   boxHex,
			SignPubHex:  signHex,
			Fingerprint: discovery.FingerprintFromBoxPubHex(boxHex),
			Alias:       alias,
			IP:          remoteAddr.IP.String(),
			Port:        remoteAddr.Port,
			Transport:   discovery.TransportLanUDP,
			PreVerified: true,
		})
	}
}
