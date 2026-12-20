package mesh

import (
	"bytes"
	"context"
	crand "crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/1nc0gn30/zothnet/pkg/crypto"
	"github.com/1nc0gn30/zothnet/pkg/discovery"
	"github.com/1nc0gn30/zothnet/pkg/identity"
	"github.com/1nc0gn30/zothnet/pkg/ledger"
	"github.com/1nc0gn30/zothnet/pkg/names"
	"github.com/1nc0gn30/zothnet/pkg/onion"
	"github.com/1nc0gn30/zothnet/pkg/storage"
)

// MessageEvent represents an incoming decrypted mesh message
type MessageEvent struct {
	ID        string    `json:"id"`
	FromID    string    `json:"from_id"`
	FromAlias string    `json:"from_alias"`
	Content   string    `json:"content"`
	IsOnion   bool      `json:"is_onion"`
	Timestamp time.Time `json:"timestamp"`
}

// PeerInfo represents a live peer in the mesh
type PeerInfo struct {
	NodeID    string    `json:"node_id"`
	ShortID   string    `json:"short_id"`
	Alias     string    `json:"alias"`
	Endpoint  string    `json:"endpoint"`
	LatencyMs int64     `json:"latency_ms"`
	Score     float64   `json:"score"`
	LastSeen  time.Time `json:"last_seen"`
}

// NodeStats holds wire packet and routing counters for a mesh node.
type NodeStats struct {
	PacketsSent     uint64 `json:"packets_sent"`
	PacketsReceived uint64 `json:"packets_received"`
	PacketsRelayed  uint64 `json:"packets_relayed"`
	BytesSent       uint64 `json:"bytes_sent"`
	BytesReceived   uint64 `json:"bytes_received"`
	HeartbeatsSent  uint64 `json:"heartbeats_sent"`
	HeartbeatsRecv  uint64 `json:"heartbeats_recv"`
	DHTQueriesSent  uint64 `json:"dht_queries_sent"`
	DHTQueriesRecv  uint64 `json:"dht_queries_recv"`
}

// Node represents the autonomous ZothNet mesh node
type Node struct {
	ID             *identity.Identity
	ListenUDP      int
	netMu          sync.RWMutex
	PublicEndpoint string // Reflexive public WAN endpoint discovered via STUN (e.g. "160.19.0.125:56109")
	PublicIP       net.IP
	conn           *net.UDPConn
	mcastConn      *net.UDPConn
	beacon         *discovery.Broadcaster
	mdns           *discovery.MDNSService
	nearby         *discovery.NearbyManager
	room           *RoomEngine
	fileDrops      *FileDropEngine
	guard          *onion.Guard
	dht            *discovery.DHT
	topics         *TopicEngine
	mailbox        *Mailbox
	names          *names.Registry
	storage        *storage.BlockStore
	ledger         *ledger.Lattice

	// Pending forward-secret ephemeral handshakes keyed by hex initiator nonce
	hsMu              sync.Mutex
	pendingHandshakes map[string]*pendingHandshake

	// Peer sessions (keyed by clean hex BoxPub)
	peersMu sync.RWMutex
	peers   map[string]*PeerSession

	// Message subscribers
	subMu sync.RWMutex
	subs  []chan MessageEvent

	// Block request waiters (CID -> list of channels waiting for raw block bytes)
	blockWaitMu  sync.Mutex
	blockWaiters map[string][]chan []byte

	// Packet stats (accessed atomically; use GetStats() for snapshots)
	Stats NodeStats

	// Mesh radio active toggle (false = active, true = paused by user)
	meshPaused atomic.Bool

	ctx    context.Context
	cancel context.CancelFunc
}

type pendingHandshake struct {
	ephemPriv [32]byte
	nonce     [16]byte
	targetHex string
	createdAt time.Time
}

// GetStats returns a race-free atomic snapshot of node traffic counters.
func (n *Node) GetStats() NodeStats {
	return NodeStats{
		PacketsSent:     atomic.LoadUint64(&n.Stats.PacketsSent),
		PacketsReceived: atomic.LoadUint64(&n.Stats.PacketsReceived),
		PacketsRelayed:  atomic.LoadUint64(&n.Stats.PacketsRelayed),
		BytesSent:       atomic.LoadUint64(&n.Stats.BytesSent),
		BytesReceived:   atomic.LoadUint64(&n.Stats.BytesReceived),
		HeartbeatsSent:  atomic.LoadUint64(&n.Stats.HeartbeatsSent),
		HeartbeatsRecv:  atomic.LoadUint64(&n.Stats.HeartbeatsRecv),
		DHTQueriesSent:  atomic.LoadUint64(&n.Stats.DHTQueriesSent),
		DHTQueriesRecv:  atomic.LoadUint64(&n.Stats.DHTQueriesRecv),
	}
}

// GetPublicEndpoint returns the node's STUN-discovered WAN endpoint safely.
func (n *Node) GetPublicEndpoint() string {
	n.netMu.RLock()
	defer n.netMu.RUnlock()
	return n.PublicEndpoint
}

func shortPrefix(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + ".."
}

// PeerSession holds ephemeral keys and network address for a connected node
type PeerSession struct {
	NodeID              string
	BoxPub              [32]byte
	SignPub             [32]byte
	Alias               string
	RemoteAddr          *net.UDPAddr
	SharedKey           [32]byte
	EphemeralKey        [32]byte
	HasEphemeralKey     bool
	AltEphemeralKey     [32]byte
	HasAltEphemeralKey  bool
	PrevEphemeralKeys   [][32]byte
	HandshakeVerified   bool
	Transport           string
	LastSeen            time.Time
	LatencyMs           int64
	Score               float64
	PingsSent           uint64
	PingsReceived       uint64
	ConsecutiveFails    int
	IsAnchor            bool
}

// ActiveAEADKey returns the forward-secret ephemeral ChaCha20-Poly1305 key if
// an authenticated handshake has completed, falling back to the HKDF-derived pairwise key.
func (s *PeerSession) ActiveAEADKey() [32]byte {
	if s.HasEphemeralKey {
		return s.EphemeralKey
	}
	return s.SharedKey
}

// NewNode initializes a sovereign ZothNet mesh node
func NewNode(id *identity.Identity, port int) (*Node, error) {
	if port <= 0 {
		port = discovery.DefaultBeaconPort
	}

	ctx, cancel := context.WithCancel(context.Background())
	beacon := discovery.NewBroadcaster(id, port)
	dht := discovery.NewDHT(id.BoxPub, uint16(port), id.Alias)

	roomPath := ""
	trustPath := ""
	fileDropDir := ""
	if id != nil && id.FilePath != "" {
		baseDir := filepath.Dir(id.FilePath)
		roomPath = filepath.Join(baseDir, "room_messages.json")
		trustPath = filepath.Join(baseDir, "trusted_peers.json")
		fileDropDir = filepath.Join(baseDir, "filedrops")
	}
	nearbyMgr := discovery.NewNearbyManager(id.BoxPubHex)
	if trustPath != "" {
		nearbyMgr.SetTrustStorePath(trustPath)
	}

	node := &Node{
		ID:                id,
		ListenUDP:         port,
		beacon:            beacon,
		nearby:            nearbyMgr,
		room:              NewRoomEngine(roomPath),
		fileDrops:         NewFileDropEngine(fileDropDir),
		guard:             onion.NewGuard(),
		dht:               dht,
		pendingHandshakes: make(map[string]*pendingHandshake),
		peers:             make(map[string]*PeerSession),
		blockWaiters:      make(map[string][]chan []byte),
		ctx:               ctx,
		cancel:            cancel,
	}
	node.mdns = discovery.NewMDNSService(id, port, func(req discovery.NearbyInjectRequest) {
		_, _ = node.IngestNearbyPeer(req)
	})
	node.topics = NewTopicEngine(node)
	node.mailbox = NewMailbox(DefaultMailboxConfig())

	namesReg, err := names.NewRegistry(id, "")
	if err != nil {
		log.Printf("[ZothNet Names] Warning: could not init names registry: %v", err)
	}
	node.names = namesReg

	blockStore, err := storage.NewBlockStore("")
	if err != nil {
		log.Printf("[ZothNet Storage] Warning: could not init block store: %v", err)
	}
	node.storage = blockStore

	lat, err := ledger.NewLattice(id, "")
	if err != nil {
		log.Printf("[ZothNet Ledger] Warning: could not init Vaelor L1 DAG ledger: %v", err)
	}
	node.ledger = lat

	return node, nil
}

// Ledger returns the node's native Vaelor L1 DAG ledger
func (n *Node) Ledger() *ledger.Lattice {
	return n.ledger
}

// SendVaelor creates and commits a SEND block on this account's lattice,
// then broadcasts a transaction notification over the mesh.
func (n *Node) SendVaelor(recipient string, amount float64, memo string) (*ledger.Block, error) {
	if n.ledger == nil {
		return nil, errors.New("ledger not initialized")
	}

	blk, err := n.ledger.Send(recipient, amount, memo)
	if err != nil {
		return nil, err
	}

	// Gossip transaction over #trade topic for mesh-wide visibility
	go func() {
		msg := fmt.Sprintf("[VAELOR L1] %s sent %.2f VLR to %s (hash: %s, $0.00 gas)",
			n.ID.GetAlias(), amount, shortPrefix(recipient, 14), blk.Hash)
		_ = n.PublishTopic("trade", []byte(msg))
	}()

	return blk, nil
}

// FaucetVaelor claims testnet VLR tokens and broadcasts confirmation
func (n *Node) FaucetVaelor(amount float64) (*ledger.Block, error) {
	if n.ledger == nil {
		return nil, errors.New("ledger not initialized")
	}

	blk, err := n.ledger.Faucet(amount)
	if err != nil {
		return nil, err
	}

	return blk, nil
}

// SetGuard allows configuring a custom guard (e.g. for high-throughput testing)
func (n *Node) SetGuard(g *onion.Guard) {
	if n.guard != nil && n.guard != g {
		n.guard.Close()
	}
	n.guard = g
}

// DHT returns the node's distributed hash table instance
func (n *Node) DHT() *discovery.DHT {
	return n.dht
}

// Start boots the mesh node, binds UDP listeners, and connects to peers
func (n *Node) Start() error {
	addr := &net.UDPAddr{
		Port: n.ListenUDP,
		IP:   net.IPv4zero,
	}

	conn, err := net.ListenUDP("udp4", addr)
	if err != nil {
		return fmt.Errorf("failed to bind ZothNet UDP socket on port %d: %w", n.ListenUDP, err)
	}
	// Best-effort larger socket buffers for multi-megabyte TypeFileChunk transfers
	_ = conn.SetReadBuffer(4 * 1024 * 1024)
	_ = conn.SetWriteBuffer(4 * 1024 * 1024)
	n.conn = conn

	// Start background signed beacon broadcasting
	n.beacon.Start()

	// Start best-effort LAN/Wi-Fi multicast listener (239.42.69.1:<port>)
	go n.startMulticastLoop()

	// Start best-effort zero-config mDNS/DNS-SD announcer & querier (_zothnet._tcp.local.)
	if n.mdns != nil {
		go func() {
			_ = n.mdns.Start()
		}()
	}

	// Inbound packet routing loop
	go n.readPacketLoop()

	// Periodic NAT keepalive / UDP heartbeat ping loop to keep residential NAT router bindings open
	go n.keepaliveLoop()

	// Distributed DHT peer discovery & bucket maintenance loop
	go n.dhtMaintenanceLoop()

	// Decentralized .zoth Name Service (ZNS) GossipSub sync loop
	go n.namesSyncLoop()

	// Decentralized CAS Merkle Swarm GossipSub sync loop
	go n.blocksSyncLoop()

	// RFC 5389 STUN Public WAN IP/Port discovery loop
	go n.stunDiscoveryLoop()

	log.Printf("[ZothNet] Sovereign node online | Address: %s (%s) | Listening on UDP :%d", n.ID.NodeID(), n.ID.Alias, n.ListenUDP)
	return nil
}

// Stop shuts down the node cleanly
func (n *Node) Stop() {
	n.cancel()
	if n.beacon != nil {
		n.beacon.Stop()
	}
	if n.mdns != nil {
		n.mdns.Stop()
	}
	if n.guard != nil {
		n.guard.Close()
	}
	if n.mcastConn != nil {
		_ = n.mcastConn.Close()
	}
	if n.conn != nil {
		_ = n.conn.Close()
	}
}

// Subscribe returns a channel receiving decrypted incoming messages
func (n *Node) Subscribe() chan MessageEvent {
	n.subMu.Lock()
	defer n.subMu.Unlock()
	ch := make(chan MessageEvent, 64)
	n.subs = append(n.subs, ch)
	return ch
}

// Unsubscribe removes a message event subscriber channel.
func (n *Node) Unsubscribe(ch chan MessageEvent) {
	n.subMu.Lock()
	defer n.subMu.Unlock()
	out := n.subs[:0]
	for _, s := range n.subs {
		if s != ch {
			out = append(out, s)
		}
	}
	n.subs = out
}

func (n *Node) broadcastMessageEvent(evt MessageEvent) {
	n.subMu.RLock()
	defer n.subMu.RUnlock()
	for _, ch := range n.subs {
		select {
		case ch <- evt:
		default:
		}
	}
}

// ConnectManual allows connecting to a remote peer by IP:Port or pairing URI (zoth://mesh/connect?...)
func (n *Node) ConnectManual(endpoint string) error {
	rawEndpoint := strings.TrimSpace(endpoint)
	if strings.Contains(rawEndpoint, "addr=") || strings.HasPrefix(rawEndpoint, "zoth://") {
		if idx := strings.Index(rawEndpoint, "?"); idx != -1 {
			queryStr := rawEndpoint[idx+1:]
			params := strings.Split(queryStr, "&")
			for _, p := range params {
				kv := strings.SplitN(p, "=", 2)
				if len(kv) == 2 && kv[0] == "addr" {
					rawEndpoint = kv[1]
					break
				}
			}
		}
	}

	udpAddr, err := net.ResolveUDPAddr("udp4", rawEndpoint)
	if err != nil {
		return fmt.Errorf("invalid endpoint: %w", err)
	}

	// 1. Send Ed25519-signed v2 beacon probe
	alias := n.ID.GetAlias()
	var beaconNonce [16]byte
	_, _ = io.ReadFull(crand.Reader, beaconNonce[:])
	beaconPacket, err := onion.EncodeSignedBeacon(n.ID.SignPriv, n.ID.BoxPub, uint16(n.ListenUDP), alias, time.Now().Unix(), beaconNonce)
	if err == nil && n.conn != nil {
		_, _ = n.conn.WriteToUDP(beaconPacket[:], udpAddr)
	}

	// 1b. Send forward-secret ephemeral X25519 + Ed25519 handshake initiation
	_ = n.sendHandshakeInit(udpAddr, "")

	// 2. Send immediate NAT keepalive / heartbeat probe
	now := time.Now().UnixNano()
	hbPacket, err := onion.EncodeHeartbeat(onion.HeartbeatPing, n.ID.BoxPub, now, uint16(n.ListenUDP), alias)
	if err == nil && n.conn != nil {
		_, _ = n.conn.WriteToUDP(hbPacket[:], udpAddr)
		atomic.AddUint64(&n.Stats.HeartbeatsSent, 1)
		atomic.AddUint64(&n.Stats.PacketsSent, 1)
		atomic.AddUint64(&n.Stats.BytesSent, onion.PacketSize)
	}

	// 3. Send DHT FindNode query for our own ID to discover all peers known by anchor
	dhtQuery, err := n.dht.CreateQuery(n.ID.BoxPub)
	if err == nil && n.conn != nil {
		_, _ = n.conn.WriteToUDP(dhtQuery[:], udpAddr)
		atomic.AddUint64(&n.Stats.DHTQueriesSent, 1)
		atomic.AddUint64(&n.Stats.PacketsSent, 1)
		atomic.AddUint64(&n.Stats.BytesSent, onion.PacketSize)
	}

	return nil
}

// PairURI returns the deep link pairing URI for this node, incorporating public WAN endpoint if discovered
func (n *Node) PairURI() string {
	endpoint := n.GetPublicEndpoint()
	if endpoint == "" {
		endpoint = fmt.Sprintf("127.0.0.1:%d", n.ListenUDP)
	}
	return fmt.Sprintf("zoth://mesh/connect?addr=%s&pub=%s&alias=%s",
		endpoint, n.ID.BoxPubHex, n.ID.GetAlias())
}

// PingPeer sends an immediate keepalive ping to a peer and tracks RTT latency
func (n *Node) PingPeer(destID string) error {
	cleanDest := identity.CleanNodeID(destID)

	n.peersMu.RLock()
	session, found := n.peers[cleanDest]
	var remoteAddr *net.UDPAddr
	if found && session.RemoteAddr != nil {
		addrCopy := *session.RemoteAddr
		remoteAddr = &addrCopy
	}
	n.peersMu.RUnlock()

	if !found || remoteAddr == nil {
		return fmt.Errorf("peer %s not found or has no remote endpoint", shortPrefix(cleanDest, 8))
	}

	now := time.Now().UnixNano()
	hbPacket, err := onion.EncodeHeartbeat(onion.HeartbeatPing, n.ID.BoxPub, now, uint16(n.ListenUDP), n.ID.GetAlias())
	if err != nil {
		return err
	}

	_, err = n.conn.WriteToUDP(hbPacket[:], remoteAddr)
	if err == nil {
		n.peersMu.Lock()
		if s, ok := n.peers[cleanDest]; ok {
			s.PingsSent++
		}
		n.peersMu.Unlock()
		atomic.AddUint64(&n.Stats.HeartbeatsSent, 1)
		atomic.AddUint64(&n.Stats.PacketsSent, 1)
		atomic.AddUint64(&n.Stats.BytesSent, onion.PacketSize)
	}
	return err
}

// startMulticastLoop listens on the ZothNet LAN/Wi-Fi multicast group 239.42.69.1:<port>
// so peers on Wi-Fi networks that filter 255.255.255.255 still discover each other.
func (n *Node) startMulticastLoop() {
	maddr, err := net.ResolveUDPAddr("udp4", fmt.Sprintf("%s:%d", discovery.MulticastGroupIP, n.ListenUDP))
	if err != nil {
		return
	}
	mconn, err := net.ListenMulticastUDP("udp4", nil, maddr)
	if err != nil {
		return
	}
	n.mcastConn = mconn
	buf := make([]byte, onion.PacketSize*2)
	for {
		select {
		case <-n.ctx.Done():
			return
		default:
		}
		bytesRead, remoteAddr, err := mconn.ReadFromUDP(buf)
		if err != nil {
			if n.ctx.Err() != nil {
				return
			}
			time.Sleep(25 * time.Millisecond)
			continue
		}
		if bytesRead < onion.PacketSize {
			continue
		}
		var frame onion.RawPacket
		copy(frame[:], buf[:onion.PacketSize])
		n.dispatchInboundFrame(frame, remoteAddr, uint64(bytesRead))
	}
}

// readPacketLoop ingests fixed 1280-byte wire frames and dispatches them
func (n *Node) readPacketLoop() {
	buf := make([]byte, onion.PacketSize*2)
	for {
		select {
		case <-n.ctx.Done():
			return
		default:
		}

		bytesRead, remoteAddr, err := n.conn.ReadFromUDP(buf)
		if err != nil {
			if n.ctx.Err() != nil {
				return
			}
			time.Sleep(10 * time.Millisecond)
			continue
		}

		if bytesRead < onion.PacketSize {
			continue // Drop undersized/malformed packets
		}

		var frame onion.RawPacket
		copy(frame[:], buf[:onion.PacketSize])
		n.dispatchInboundFrame(frame, remoteAddr, uint64(bytesRead))
	}
}

func (n *Node) dispatchInboundFrame(frame onion.RawPacket, remoteAddr *net.UDPAddr, bytesRead uint64) {
	atomic.AddUint64(&n.Stats.PacketsReceived, 1)
	atomic.AddUint64(&n.Stats.BytesReceived, bytesRead)

	// Protocol Guard: Anti-Replay, Token-Bucket Rate Limiter & IP Ban check
	if n.guard != nil && !n.guard.ValidateInbound(remoteAddr, frame) {
		return // Drop replayed, flooded, or banned packets
	}

	// Inspect packet type
	packetType := frame[4]
	switch packetType {
	case onion.TypeBeacon:
		n.handleBeacon(frame, remoteAddr)

	case onion.TypeHandshakeInit:
		n.handleHandshakeInit(frame, remoteAddr)

	case onion.TypeHandshakeResp:
		n.handleHandshakeResp(frame, remoteAddr)

	case onion.TypeHeartbeat:
		n.handleHeartbeat(frame, remoteAddr)

	case onion.TypeDHTQuery:
		n.handleDHTQuery(frame, remoteAddr)

	case onion.TypeDHTResponse:
		n.handleDHTResponse(frame, remoteAddr)

	case onion.TypeDirectData:
		n.handleDirectData(frame, remoteAddr)

	case onion.TypeOnionRoute:
		n.handleOnionRoute(frame)

	case onion.TypeTopicMessage:
		n.handleTopicMessage(frame, remoteAddr)

	case onion.TypeRoomBroadcast:
		n.handleRoomBroadcast(frame, remoteAddr)

	case onion.TypeFileChunk:
		n.handleFileChunk(frame, remoteAddr)
	}
}

func (n *Node) handleTopicMessage(frame onion.RawPacket, remoteAddr *net.UDPAddr) {
	if n.topics != nil {
		if err := n.topics.HandleInboundPacket(frame, remoteAddr); err != nil {
			log.Printf("[ZothNet GossipSub] Dropped invalid topic frame: %v", err)
		}
	}
}

func (n *Node) handleBeacon(frame onion.RawPacket, remoteAddr *net.UDPAddr) {
	sb, err := onion.ParseSignedBeacon(frame)
	if err != nil {
		if n.nearby != nil {
			n.nearby.RecordRejectedBeacon()
		}
		return
	}
	if bytes.Equal(sb.BoxPub[:], n.ID.BoxPub[:]) {
		return
	}

	signHex := hex.EncodeToString(sb.SignPub[:])
	nonceHex := hex.EncodeToString(sb.Nonce[:])
	if n.nearby != nil {
		if err := n.nearby.CheckBeaconReplay(signHex, nonceHex, sb.Timestamp); err != nil {
			return // Drop stale or replayed discovery beacon
		}
	}

	addrCopy := *remoteAddr
	if sb.ListenPort > 0 {
		addrCopy.Port = int(sb.ListenPort)
	}
	hexKey := hex.EncodeToString(sb.BoxPub[:])
	now := time.Now()
	needHandshake := false

	n.peersMu.Lock()
	existing, found := n.peers[hexKey]
	if !found {
		shared, err := crypto.DerivePairwiseAEADKey(n.ID.BoxPriv, sb.BoxPub, n.ID.BoxPub)
		if err != nil {
			n.peersMu.Unlock()
			return
		}
		session := &PeerSession{
			NodeID:     "zoth:" + hexKey,
			BoxPub:     sb.BoxPub,
			SignPub:    sb.SignPub,
			Alias:      sb.Alias,
			RemoteAddr: &addrCopy,
			SharedKey:  shared,
			Transport:  discovery.TransportLanUDP,
			LastSeen:   now,
			Score:      50.0,
		}
		n.peers[hexKey] = session
		needHandshake = true
		log.Printf("[ZothNet Discovery] Verified signed beacon from %s (%s) @ %s", hexKey[:10]+"..", sb.Alias, addrCopy.String())
	} else {
		existing.RemoteAddr = &addrCopy
		existing.SignPub = sb.SignPub
		existing.LastSeen = now
		if sb.Alias != "" {
			existing.Alias = sb.Alias
		}
		if !existing.HandshakeVerified {
			needHandshake = true
		}
	}

	// Update DHT routing table
	contact := discovery.Contact{
		BoxPub:     sb.BoxPub,
		NodeID:     "zoth:" + hexKey,
		Alias:      sb.Alias,
		RemoteAddr: &addrCopy,
		LastSeen:   now,
		Score:      50.0,
	}
	if found {
		contact.LatencyMs = existing.LatencyMs
		contact.Score = existing.Score
		contact.PingsSent = existing.PingsSent
		contact.PingsRecv = existing.PingsReceived
		contact.ConsecutiveFails = existing.ConsecutiveFails
	}
	n.dht.Table.AddOrUpdate(contact)
	n.peersMu.Unlock()

	// Merge verified LAN UDP peer into Nearby Wi-Fi Radar
	if n.nearby != nil {
		_, _ = n.nearby.Ingest(discovery.NearbyInjectRequest{
			PeerID:          "zoth:" + hexKey,
			BoxPubHex:       hexKey,
			SignPubHex:      signHex,
			Fingerprint:     discovery.FingerprintFromBoxPubHex(hexKey),
			Alias:           sb.Alias,
			IP:              addrCopy.IP.String(),
			Port:            addrCopy.Port,
			Transport:       discovery.TransportLanUDP,
			BeaconVersion:   "2",
			BeaconTimestamp: sb.Timestamp,
			BeaconNonce:     nonceHex,
			PreVerified:     true,
		})
		n.nearby.SyncMeshConnection(hexKey, true, -1, found && existing.HandshakeVerified)
	}

	// Auto-upgrade to forward-secret ephemeral X25519 handshake
	if needHandshake && bytes.Compare(n.ID.BoxPub[:], sb.BoxPub[:]) < 0 {
		go func(target *net.UDPAddr, targetHex string) {
			_ = n.sendHandshakeInit(target, targetHex)
		}(&addrCopy, hexKey)
	}
}

func (n *Node) sendHandshakeInit(remoteAddr *net.UDPAddr, targetHex string) error {
	if remoteAddr == nil || n.conn == nil || n.ID == nil {
		return errors.New("udp transport not ready")
	}
	ephemPub, ephemPriv, err := crypto.GenerateEphemeralKeypair()
	if err != nil {
		return err
	}
	var nonce [16]byte
	if _, err := io.ReadFull(crand.Reader, nonce[:]); err != nil {
		return err
	}

	pkt, err := onion.EncodeHandshakeInit(n.ID.SignPriv, n.ID.BoxPub, ephemPub, uint16(n.ListenUDP), n.ID.GetAlias(), time.Now().Unix(), nonce)
	if err != nil {
		return err
	}

	nonceHex := hex.EncodeToString(nonce[:])
	n.hsMu.Lock()
	now := time.Now()
	if len(n.pendingHandshakes) > 128 {
		for k, p := range n.pendingHandshakes {
			if now.Sub(p.createdAt) > 2*time.Minute {
				delete(n.pendingHandshakes, k)
			}
		}
	}
	n.pendingHandshakes[nonceHex] = &pendingHandshake{
		ephemPriv: ephemPriv,
		nonce:     nonce,
		targetHex: targetHex,
		createdAt: now,
	}
	n.hsMu.Unlock()

	_, err = n.conn.WriteToUDP(pkt[:], remoteAddr)
	if err == nil {
		atomic.AddUint64(&n.Stats.PacketsSent, 1)
		atomic.AddUint64(&n.Stats.BytesSent, onion.PacketSize)
	}
	return err
}

func (n *Node) handleHandshakeInit(frame onion.RawPacket, remoteAddr *net.UDPAddr) {
	hp, err := onion.ParseHandshake(frame)
	if err != nil || hp.PacketType != onion.TypeHandshakeInit {
		if n.nearby != nil {
			n.nearby.RecordRejectedBeacon()
		}
		return
	}
	if bytes.Equal(hp.BoxPub[:], n.ID.BoxPub[:]) {
		return
	}

	signHex := hex.EncodeToString(hp.SignPub[:])
	nonceHex := hex.EncodeToString(hp.Nonce[:])
	if n.nearby != nil {
		if err := n.nearby.CheckBeaconReplay(signHex, nonceHex, hp.Timestamp); err != nil {
			return
		}
	}

	respEphemPub, respEphemPriv, err := crypto.GenerateEphemeralKeypair()
	if err != nil {
		return
	}
	var respNonce [16]byte
	if _, err := io.ReadFull(crand.Reader, respNonce[:]); err != nil {
		return
	}

	sessionKey, err := crypto.DeriveEphemeralHandshakeKey(
		respEphemPriv, hp.EphemeralPub,
		n.ID.BoxPriv, hp.BoxPub, n.ID.BoxPub,
		hp.Nonce, respNonce,
	)
	if err != nil {
		return
	}
	staticKey, err := crypto.DerivePairwiseAEADKey(n.ID.BoxPriv, hp.BoxPub, n.ID.BoxPub)
	if err != nil {
		return
	}

	addrCopy := *remoteAddr
	if hp.Port > 0 {
		addrCopy.Port = int(hp.Port)
	}
	hexKey := hex.EncodeToString(hp.BoxPub[:])
	now := time.Now()

	n.peersMu.Lock()
	session, exists := n.peers[hexKey]
	if !exists {
		session = &PeerSession{
			NodeID:            "zoth:" + hexKey,
			BoxPub:            hp.BoxPub,
			SignPub:           hp.SignPub,
			Alias:             hp.Alias,
			RemoteAddr:        &addrCopy,
			SharedKey:         staticKey,
			EphemeralKey:      sessionKey,
			HasEphemeralKey:   true,
			HandshakeVerified: true,
			Transport:         discovery.TransportLanUDP,
			LastSeen:          now,
			Score:             65.0,
		}
		n.peers[hexKey] = session
	} else {
		session.RemoteAddr = &addrCopy
		session.SignPub = hp.SignPub
		session.SharedKey = staticKey
		session.LastSeen = now
		if hp.Alias != "" {
			session.Alias = hp.Alias
		}
		if session.HasEphemeralKey && bytes.Compare(n.ID.BoxPub[:], hp.BoxPub[:]) < 0 {
			if session.HasAltEphemeralKey {
				session.PrevEphemeralKeys = append(session.PrevEphemeralKeys, session.AltEphemeralKey)
				if len(session.PrevEphemeralKeys) > 4 {
					session.PrevEphemeralKeys = session.PrevEphemeralKeys[len(session.PrevEphemeralKeys)-4:]
				}
			}
			session.AltEphemeralKey = sessionKey
			session.HasAltEphemeralKey = true
		} else {
			if session.HasAltEphemeralKey {
				session.PrevEphemeralKeys = append(session.PrevEphemeralKeys, session.AltEphemeralKey)
				if len(session.PrevEphemeralKeys) > 4 {
					session.PrevEphemeralKeys = session.PrevEphemeralKeys[len(session.PrevEphemeralKeys)-4:]
				}
			}
			if session.HasEphemeralKey {
				session.AltEphemeralKey = session.EphemeralKey
				session.HasAltEphemeralKey = true
			}
			session.EphemeralKey = sessionKey
			session.HasEphemeralKey = true
		}
		session.HandshakeVerified = true
	}
	n.dht.Table.AddOrUpdate(discovery.Contact{
		BoxPub:     session.BoxPub,
		NodeID:     session.NodeID,
		Alias:      session.Alias,
		RemoteAddr: session.RemoteAddr,
		LastSeen:   now,
		Score:      session.Score,
	})
	n.peersMu.Unlock()

	// Reply with signed HandshakeResp
	respPkt, err := onion.EncodeHandshakeResp(n.ID.SignPriv, n.ID.BoxPub, respEphemPub, uint16(n.ListenUDP), n.ID.GetAlias(), time.Now().Unix(), respNonce, hp.Nonce)
	if err == nil && n.conn != nil {
		_, _ = n.conn.WriteToUDP(respPkt[:], &addrCopy)
		atomic.AddUint64(&n.Stats.PacketsSent, 1)
		atomic.AddUint64(&n.Stats.BytesSent, onion.PacketSize)
	}

	if n.nearby != nil {
		_, _ = n.nearby.Ingest(discovery.NearbyInjectRequest{
			PeerID:          "zoth:" + hexKey,
			BoxPubHex:       hexKey,
			SignPubHex:      signHex,
			Fingerprint:     discovery.FingerprintFromBoxPubHex(hexKey),
			Alias:           hp.Alias,
			IP:              addrCopy.IP.String(),
			Port:            addrCopy.Port,
			Transport:       discovery.TransportLanUDP,
			BeaconVersion:   "2",
			BeaconTimestamp: hp.Timestamp,
			BeaconNonce:     nonceHex,
			PreVerified:     true,
		})
		n.nearby.MarkHandshakeComplete(hexKey, addrCopy.String(), -1)
	}
}

func (n *Node) handleHandshakeResp(frame onion.RawPacket, remoteAddr *net.UDPAddr) {
	hp, err := onion.ParseHandshake(frame)
	if err != nil || hp.PacketType != onion.TypeHandshakeResp {
		if n.nearby != nil {
			n.nearby.RecordRejectedBeacon()
		}
		return
	}
	if bytes.Equal(hp.BoxPub[:], n.ID.BoxPub[:]) {
		return
	}

	signHex := hex.EncodeToString(hp.SignPub[:])
	nonceHex := hex.EncodeToString(hp.Nonce[:])
	if n.nearby != nil {
		if err := n.nearby.CheckBeaconReplay(signHex, nonceHex, hp.Timestamp); err != nil {
			return
		}
	}

	echoHex := hex.EncodeToString(hp.EchoNonce[:])
	n.hsMu.Lock()
	pending, ok := n.pendingHandshakes[echoHex]
	if ok {
		delete(n.pendingHandshakes, echoHex)
	}
	n.hsMu.Unlock()
	if !ok {
		return
	}

	sessionKey, err := crypto.DeriveEphemeralHandshakeKey(
		pending.ephemPriv, hp.EphemeralPub,
		n.ID.BoxPriv, hp.BoxPub, n.ID.BoxPub,
		pending.nonce, hp.Nonce,
	)
	if err != nil {
		return
	}
	staticKey, err := crypto.DerivePairwiseAEADKey(n.ID.BoxPriv, hp.BoxPub, n.ID.BoxPub)
	if err != nil {
		return
	}

	addrCopy := *remoteAddr
	if hp.Port > 0 {
		addrCopy.Port = int(hp.Port)
	}
	hexKey := hex.EncodeToString(hp.BoxPub[:])
	now := time.Now()
	rttMs := now.Sub(pending.createdAt).Milliseconds()
	if rttMs < 0 {
		rttMs = 0
	}

	n.peersMu.Lock()
	session, exists := n.peers[hexKey]
	if !exists {
		session = &PeerSession{
			NodeID:            "zoth:" + hexKey,
			BoxPub:            hp.BoxPub,
			SignPub:           hp.SignPub,
			Alias:             hp.Alias,
			RemoteAddr:        &addrCopy,
			SharedKey:         staticKey,
			EphemeralKey:      sessionKey,
			HasEphemeralKey:   true,
			HandshakeVerified: true,
			Transport:         discovery.TransportLanUDP,
			LatencyMs:         rttMs,
			LastSeen:          now,
			Score:             75.0,
		}
		n.peers[hexKey] = session
	} else {
		session.RemoteAddr = &addrCopy
		session.SignPub = hp.SignPub
		session.SharedKey = staticKey
		if session.HasAltEphemeralKey {
			session.PrevEphemeralKeys = append(session.PrevEphemeralKeys, session.AltEphemeralKey)
			if len(session.PrevEphemeralKeys) > 4 {
				session.PrevEphemeralKeys = session.PrevEphemeralKeys[len(session.PrevEphemeralKeys)-4:]
			}
		}
		if session.HasEphemeralKey {
			session.AltEphemeralKey = session.EphemeralKey
			session.HasAltEphemeralKey = true
		}
		session.EphemeralKey = sessionKey
		session.HasEphemeralKey = true
		session.HandshakeVerified = true
		session.LatencyMs = rttMs
		session.LastSeen = now
		if hp.Alias != "" {
			session.Alias = hp.Alias
		}
	}
	n.dht.Table.AddOrUpdate(discovery.Contact{
		BoxPub:     session.BoxPub,
		NodeID:     session.NodeID,
		Alias:      session.Alias,
		RemoteAddr: session.RemoteAddr,
		LatencyMs:  rttMs,
		LastSeen:   now,
		Score:      session.Score,
	})
	n.peersMu.Unlock()

	if n.nearby != nil {
		_, _ = n.nearby.Ingest(discovery.NearbyInjectRequest{
			PeerID:          "zoth:" + hexKey,
			BoxPubHex:       hexKey,
			SignPubHex:      signHex,
			Fingerprint:     discovery.FingerprintFromBoxPubHex(hexKey),
			Alias:           hp.Alias,
			IP:              addrCopy.IP.String(),
			Port:            addrCopy.Port,
			Transport:       discovery.TransportLanUDP,
			BeaconVersion:   "2",
			BeaconTimestamp: hp.Timestamp,
			BeaconNonce:     nonceHex,
			PreVerified:     true,
		})
		n.nearby.MarkHandshakeComplete(hexKey, addrCopy.String(), rttMs)
	}
}

func (n *Node) handleHeartbeat(frame onion.RawPacket, remoteAddr *net.UDPAddr) {
	hb, err := onion.ParseHeartbeat(frame)
	if err != nil || bytes.Equal(hb.SenderPub[:], n.ID.BoxPub[:]) {
		return
	}

	atomic.AddUint64(&n.Stats.HeartbeatsRecv, 1)
	hexKey := hex.EncodeToString(hb.SenderPub[:])
	addrCopy := *remoteAddr
	if hb.Port > 0 {
		addrCopy.Port = int(hb.Port)
	}

	now := time.Now()

	n.peersMu.Lock()
	session, found := n.peers[hexKey]
	if !found {
		shared, _ := crypto.DerivePairwiseAEADKey(n.ID.BoxPriv, hb.SenderPub, n.ID.BoxPub)
		session = &PeerSession{
			NodeID:     "zoth:" + hexKey,
			BoxPub:     hb.SenderPub,
			Alias:      hb.Alias,
			RemoteAddr: &addrCopy,
			SharedKey:  shared,
			LastSeen:   now,
			Score:      50.0,
		}
		n.peers[hexKey] = session
		log.Printf("[ZothNet Discovery] Peered via Heartbeat with %s (%s) @ %s", hexKey[:10]+"..", hb.Alias, addrCopy.String())
	} else {
		// Update remote address (critical for NAT hole punch, residential router port shifts & roaming)
		session.RemoteAddr = &addrCopy
		session.LastSeen = now
		if hb.Alias != "" {
			session.Alias = hb.Alias
		}
	}

	switch hb.Subtype {
	case onion.HeartbeatPing:
		// Sender wants a keepalive pong. Echo their timestamp back!
		pongPacket, err := onion.EncodeHeartbeat(onion.HeartbeatPong, n.ID.BoxPub, hb.Timestamp, uint16(n.ListenUDP), n.ID.GetAlias())
		if err == nil && n.conn != nil {
			_, _ = n.conn.WriteToUDP(pongPacket[:], remoteAddr)
			atomic.AddUint64(&n.Stats.HeartbeatsSent, 1)
			atomic.AddUint64(&n.Stats.PacketsSent, 1)
			atomic.AddUint64(&n.Stats.BytesSent, onion.PacketSize)
		}

	case onion.HeartbeatPong:
		// We received a reply to our ping! Compute RTT and update latency & peer score
		rtt := time.Since(time.Unix(0, hb.Timestamp))
		latencyMs := rtt.Milliseconds()
		if latencyMs < 0 {
			latencyMs = 0
		}
		session.LatencyMs = latencyMs
		session.PingsReceived++
		if session.PingsSent < session.PingsReceived {
			session.PingsSent = session.PingsReceived
		}
		session.ConsecutiveFails = 0
		session.Score = discovery.CalculateScore(session.LatencyMs, session.LastSeen, session.PingsSent, session.PingsReceived, session.ConsecutiveFails)
	}

	// Sync to DHT routing table
	contact := discovery.Contact{
		BoxPub:           session.BoxPub,
		NodeID:           session.NodeID,
		Alias:            session.Alias,
		RemoteAddr:       session.RemoteAddr,
		LastSeen:         session.LastSeen,
		LatencyMs:        session.LatencyMs,
		Score:            session.Score,
		PingsSent:        session.PingsSent,
		PingsRecv:        session.PingsReceived,
		ConsecutiveFails: session.ConsecutiveFails,
		IsAnchor:         session.IsAnchor,
	}
	n.dht.Table.AddOrUpdate(contact)
	n.peersMu.Unlock()

	// Drain and dispatch pending encrypted onion packets stored for this peer
	if hb.Subtype == onion.HeartbeatPing && n.mailbox != nil {
		n.drainAndDispatchMailbox(hexKey, &addrCopy)
	}
}

func (n *Node) handleDHTQuery(frame onion.RawPacket, remoteAddr *net.UDPAddr) {
	q, err := onion.ParseDHTQuery(frame)
	if err != nil || bytes.Equal(q.SenderPub[:], n.ID.BoxPub[:]) {
		return
	}

	atomic.AddUint64(&n.Stats.DHTQueriesRecv, 1)

	hexKey := hex.EncodeToString(q.SenderPub[:])
	addrCopy := *remoteAddr
	if q.Port > 0 {
		addrCopy.Port = int(q.Port)
	}

	n.peersMu.Lock()
	if _, found := n.peers[hexKey]; !found {
		shared, _ := crypto.DerivePairwiseAEADKey(n.ID.BoxPriv, q.SenderPub, n.ID.BoxPub)
		n.peers[hexKey] = &PeerSession{
			NodeID:     "zoth:" + hexKey,
			BoxPub:     q.SenderPub,
			Alias:      q.Alias,
			RemoteAddr: &addrCopy,
			SharedKey:  shared,
			LastSeen:   time.Now(),
			Score:      50.0,
		}
	} else {
		n.peers[hexKey].RemoteAddr = &addrCopy
		n.peers[hexKey].LastSeen = time.Now()
	}
	n.peersMu.Unlock()

	respFrame, err := n.dht.HandleQuery(q, remoteAddr)
	if err == nil && n.conn != nil {
		_, _ = n.conn.WriteToUDP(respFrame[:], remoteAddr)
		atomic.AddUint64(&n.Stats.PacketsSent, 1)
		atomic.AddUint64(&n.Stats.BytesSent, onion.PacketSize)
	}
}

func (n *Node) handleDHTResponse(frame onion.RawPacket, remoteAddr *net.UDPAddr) {
	resp, err := onion.ParseDHTResponse(frame)
	if err != nil || bytes.Equal(resp.ResponderPub[:], n.ID.BoxPub[:]) {
		return
	}

	discovered := n.dht.HandleResponse(resp)

	// For any newly discovered nodes, initiate peering & NAT keepalive probe
	for _, contact := range discovered {
		if bytes.Equal(contact.BoxPub[:], n.ID.BoxPub[:]) || contact.RemoteAddr == nil {
			continue
		}

		hexKey := hex.EncodeToString(contact.BoxPub[:])
		n.peersMu.Lock()
		_, exists := n.peers[hexKey]
		if !exists {
			shared, _ := crypto.DerivePairwiseAEADKey(n.ID.BoxPriv, contact.BoxPub, n.ID.BoxPub)
			n.peers[hexKey] = &PeerSession{
				NodeID:     "zoth:" + hexKey,
				BoxPub:     contact.BoxPub,
				Alias:      contact.Alias,
				RemoteAddr: contact.RemoteAddr,
				SharedKey:  shared,
				LastSeen:   contact.LastSeen,
				Score:      50.0,
			}
			log.Printf("[ZothNet DHT] Discovered new peer %s (%s) @ %s", hexKey[:10]+"..", contact.Alias, contact.RemoteAddr.String())
		}
		n.peersMu.Unlock()

		// Send immediate heartbeat probe to punch NAT and measure latency
		now := time.Now().UnixNano()
		hbPkt, err := onion.EncodeHeartbeat(onion.HeartbeatPing, n.ID.BoxPub, now, uint16(n.ListenUDP), n.ID.GetAlias())
		if err == nil && n.conn != nil {
			_, _ = n.conn.WriteToUDP(hbPkt[:], contact.RemoteAddr)
			atomic.AddUint64(&n.Stats.HeartbeatsSent, 1)
			atomic.AddUint64(&n.Stats.PacketsSent, 1)
			atomic.AddUint64(&n.Stats.BytesSent, onion.PacketSize)
		}
	}
}

func (n *Node) handleDirectData(frame onion.RawPacket, remoteAddr *net.UDPAddr) {
	var senderPub [32]byte
	copy(senderPub[:], frame[5:37])
	hexKey := hex.EncodeToString(senderPub[:])

	n.peersMu.Lock()
	session, exists := n.peers[hexKey]
	var candidateKeys [][32]byte
	var alias string
	if exists {
		if session.HasEphemeralKey {
			candidateKeys = append(candidateKeys, session.EphemeralKey)
		}
		if session.HasAltEphemeralKey {
			candidateKeys = append(candidateKeys, session.AltEphemeralKey)
		}
		for i := len(session.PrevEphemeralKeys) - 1; i >= 0; i-- {
			candidateKeys = append(candidateKeys, session.PrevEphemeralKeys[i])
		}
		candidateKeys = append(candidateKeys, session.SharedKey)
		alias = session.Alias
		session.LastSeen = time.Now()
	}
	n.peersMu.Unlock()

	if !exists {
		computed, err := crypto.DerivePairwiseAEADKey(n.ID.BoxPriv, senderPub, n.ID.BoxPub)
		if err != nil {
			return
		}
		candidateKeys = append(candidateKeys, computed)
		alias = "Peer-" + shortPrefix(hexKey, 6)
	}

	var subtype byte
	var content []byte
	var decErr error
	decrypted := false
	for _, k := range candidateKeys {
		_, st, ct, err := onion.DecodeDirectData(frame, k)
		if err == nil {
			subtype = st
			content = ct
			decrypted = true
			break
		}
		decErr = err
	}
	if !decrypted {
		_ = decErr
		return
	}

	if subtype == onion.SubtypeChat {
		evt := MessageEvent{
			ID:        fmt.Sprintf("msg-%d", time.Now().UnixNano()),
			FromID:    "zoth:" + hexKey,
			FromAlias: alias,
			Content:   string(content),
			IsOnion:   false,
			Timestamp: time.Now(),
		}
		log.Printf("[ZothNet Message] From %s (%s): %s", evt.FromAlias, evt.FromID[:10]+"..", evt.Content)
		n.broadcastMessageEvent(evt)
	} else if subtype == onion.SubtypeFile {
		n.handleDirectFileChunk(hexKey, remoteAddr, content)
	}
}

// handleOnionRoute peels one layer of the Sphinx packet
func (n *Node) handleOnionRoute(frame onion.RawPacket) {
	result, err := onion.PeelOnionLayer(frame, n.ID.BoxPriv)
	if err != nil {
		return // Silently drop invalid onion packets
	}

	if result.IsFinal {
		evt := MessageEvent{
			ID:        fmt.Sprintf("onion-%d", time.Now().UnixNano()),
			FromID:    "zoth:onion-shielded",
			FromAlias: "Shielded Onion Peer",
			Content:   string(result.Payload),
			IsOnion:   true,
			Timestamp: time.Now(),
		}
		log.Printf("[ZothNet Onion Route] Received shielded packet: %s", evt.Content)
		n.broadcastMessageEvent(evt)
		return
	}

	// Intermediate relay hop
	atomic.AddUint64(&n.Stats.PacketsRelayed, 1)
	nextHex := result.NextHopHex

	n.peersMu.RLock()
	nextPeer, found := n.peers[nextHex]
	var destAddr *net.UDPAddr
	if found && nextPeer.RemoteAddr != nil {
		addrCopy := *nextPeer.RemoteAddr
		destAddr = &addrCopy
	}
	n.peersMu.RUnlock()

	if destAddr == nil {
		if c, ok := n.dht.Table.GetByHex(nextHex); ok && c.RemoteAddr != nil {
			destAddr = c.RemoteAddr
		}
	}

	if destAddr != nil && n.conn != nil {
		_, _ = n.conn.WriteToUDP(result.NextHopFrame[:], destAddr)
		atomic.AddUint64(&n.Stats.PacketsSent, 1)
		atomic.AddUint64(&n.Stats.BytesSent, onion.PacketSize)
		log.Printf("[ZothNet Relay] Relayed Sphinx frame to hop: %s @ %s", shortPrefix(nextHex, 10), destAddr.String())
	} else {
		// Peer is offline or temporarily unreachable - store in ephemeral onion mailbox
		if n.mailbox != nil {
			if err := n.mailbox.Store(nextHex, result.NextHopFrame); err == nil {
				log.Printf("[ZothNet Mailbox] Queued encrypted Sphinx frame for offline hop: %s", nextHex[:10]+"..")
			} else {
				log.Printf("[ZothNet Mailbox] Failed to store frame for %s: %v", nextHex[:10]+"..", err)
			}
		} else {
			log.Printf("[ZothNet Relay] Dropped frame: next hop %s unknown or unreachable", nextHex[:10]+"..")
		}
	}
}

// SelectOnionRoute selects optimal relay hops based on peer score, latency, and path diversity
// Returns hops slice and the first relay session to transmit to
func (n *Node) SelectOnionRoute(destPub [32]byte, maxRelays int) ([]onion.OnionRouteHop, *PeerSession, error) {
	if maxRelays <= 0 {
		maxRelays = 3
	}

	cleanDest := hex.EncodeToString(destPub[:])

	n.peersMu.RLock()
	defer n.peersMu.RUnlock()

	var candidates []*PeerSession
	for hexKey, session := range n.peers {
		if !strings.EqualFold(hexKey, cleanDest) &&
			!bytes.Equal(session.BoxPub[:], n.ID.BoxPub[:]) &&
			session.RemoteAddr != nil &&
			session.ConsecutiveFails < 3 {
			candidates = append(candidates, session)
		}
	}

	if len(candidates) == 0 {
		return nil, nil, errors.New("no reachable relay peers available")
	}

	// Sort candidates by Score DESC, LatencyMs ASC
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Score != candidates[j].Score {
			return candidates[i].Score > candidates[j].Score
		}
		return candidates[i].LatencyMs < candidates[j].LatencyMs
	})

	// Select up to maxRelays intermediate hops
	numRelays := len(candidates)
	if numRelays > maxRelays {
		numRelays = maxRelays
	}

	selectedRelays := candidates[:numRelays]

	var hops []onion.OnionRouteHop
	for _, r := range selectedRelays {
		hops = append(hops, onion.OnionRouteHop{HopPub: r.BoxPub})
	}
	// Final hop is the destination
	hops = append(hops, onion.OnionRouteHop{HopPub: destPub})

	// Return a detached copy so callers never race with concurrent session updates
	entryCopy := *selectedRelays[0]
	if selectedRelays[0].RemoteAddr != nil {
		addrCopy := *selectedRelays[0].RemoteAddr
		entryCopy.RemoteAddr = &addrCopy
	}
	return hops, &entryCopy, nil
}

// SendMessage sends an encrypted message to a destination peer via 3-hop Sphinx onion mixnet
func (n *Node) SendMessage(destID string, message string) error {
	cleanDest := identity.CleanNodeID(destID)
	destBytes, err := hex.DecodeString(cleanDest)
	if err != nil || len(destBytes) != 32 {
		return errors.New("invalid destination public key (expected 64 hex chars)")
	}

	var destPub [32]byte
	copy(destPub[:], destBytes)

	// Attempt 3-hop Sphinx onion routing using highest-scoring low-latency relays
	hops, firstRelay, err := n.SelectOnionRoute(destPub, 3)
	if err == nil && len(hops) > 1 && firstRelay != nil && firstRelay.RemoteAddr != nil {
		onionPacket, err := onion.BuildOnionPacket(hops, onion.SubtypeChat, []byte(message))
		if err != nil {
			return fmt.Errorf("failed to build onion packet: %w", err)
		}

		_, err = n.conn.WriteToUDP(onionPacket[:], firstRelay.RemoteAddr)
		if err != nil {
			return fmt.Errorf("failed to send onion packet to relay: %w", err)
		}

		atomic.AddUint64(&n.Stats.PacketsSent, 1)
		atomic.AddUint64(&n.Stats.BytesSent, onion.PacketSize)

		relayCount := len(hops) - 1
		log.Printf("[ZothNet] Dispatched %d-hop Sphinx onion message via [%s (score: %.1f, %dms)] -> dest %s",
			relayCount, firstRelay.Alias, firstRelay.Score, firstRelay.LatencyMs, shortPrefix(cleanDest, 8))
		return nil
	}

	// Fallback to direct 1-hop encrypted transmission
	n.peersMu.RLock()
	directSession, directFound := n.peers[cleanDest]
	var directAddr *net.UDPAddr
	var directKey [32]byte
	var directAlias string
	if directFound && directSession.RemoteAddr != nil {
		addrCopy := *directSession.RemoteAddr
		directAddr = &addrCopy
		directKey = directSession.ActiveAEADKey()
		directAlias = directSession.Alias
	}
	n.peersMu.RUnlock()

	if directFound && directAddr != nil {
		packet, err := onion.EncodeDirectData(n.ID.BoxPub, directKey, onion.SubtypeChat, []byte(message))
		if err != nil {
			return err
		}
		_, err = n.conn.WriteToUDP(packet[:], directAddr)
		if err != nil {
			return err
		}
		atomic.AddUint64(&n.Stats.PacketsSent, 1)
		atomic.AddUint64(&n.Stats.BytesSent, onion.PacketSize)
		log.Printf("[ZothNet] Sent direct encrypted message to %s (%s)", directAlias, shortPrefix(cleanDest, 8))
		return nil
	}

	return fmt.Errorf("peer %s is not reachable (no relays or direct link found)", shortPrefix(cleanDest, 8))
}

// Broadcast sends a message to all currently connected peers
func (n *Node) Broadcast(message string) int {
	n.peersMu.RLock()
	defer n.peersMu.RUnlock()

	sentCount := 0
	for _, peer := range n.peers {
		if peer.RemoteAddr != nil {
			packet, err := onion.EncodeDirectData(n.ID.BoxPub, peer.ActiveAEADKey(), onion.SubtypeChat, []byte(message))
			if err == nil {
				_, err = n.conn.WriteToUDP(packet[:], peer.RemoteAddr)
				if err == nil {
					sentCount++
					atomic.AddUint64(&n.Stats.PacketsSent, 1)
					atomic.AddUint64(&n.Stats.BytesSent, onion.PacketSize)
				}
			}
		}
	}
	return sentCount
}

// GetPeers returns a list of active peers with latency and quality scores
func (n *Node) GetPeers() []PeerInfo {
	n.peersMu.RLock()
	defer n.peersMu.RUnlock()

	var list []PeerInfo
	for _, p := range n.peers {
		endpoint := "unknown"
		if p.RemoteAddr != nil {
			endpoint = p.RemoteAddr.String()
		}
		list = append(list, PeerInfo{
			NodeID:    p.NodeID,
			ShortID:   p.NodeID[:12] + ".." + p.NodeID[len(p.NodeID)-4:],
			Alias:     p.Alias,
			Endpoint:  endpoint,
			LatencyMs: p.LatencyMs,
			Score:     p.Score,
			LastSeen:  p.LastSeen,
		})
	}
	return list
}

// stunDiscoveryLoop periodically queries RFC 5389 STUN servers to detect reflexive public IP/Port
func (n *Node) stunDiscoveryLoop() {
	// Initial probe on node boot
	n.probeSTUN()

	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-n.ctx.Done():
			return
		case <-ticker.C:
			n.probeSTUN()
		}
	}
}

func (n *Node) probeSTUN() {
	res, err := discovery.DiscoverReflexiveAddress(nil, nil, 2500*time.Millisecond)
	if err == nil && res != nil && res.PublicIP != nil && res.PublicPort > 0 {
		ep := fmt.Sprintf("%s:%d", res.PublicIP.String(), res.PublicPort)
		n.netMu.Lock()
		n.PublicIP = res.PublicIP
		n.PublicEndpoint = ep
		n.netMu.Unlock()
		log.Printf("[ZothNet NAT] Reflexive WAN Address: %s (via %s, latency: %v)",
			ep, res.ServerUsed, res.Latency)
	}
}

// keepaliveLoop periodically pings known peers to keep residential NAT bindings open
func (n *Node) keepaliveLoop() {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-n.ctx.Done():
			return
		case <-ticker.C:
			n.sendKeepaliveProbes()
			if n.mailbox != nil {
				n.mailbox.PurgeExpired()
			}
		}
	}
}

// sendKeepaliveProbes transmits heartbeat pings to all active peers
func (n *Node) sendKeepaliveProbes() {
	n.peersMu.Lock()
	now := time.Now()
	nowNano := now.UnixNano()

	for _, session := range n.peers {
		if session.RemoteAddr == nil {
			continue
		}

		// Check if peer is stale (>45 seconds without packet)
		if now.Sub(session.LastSeen) > 45*time.Second {
			session.ConsecutiveFails++
			session.Score = discovery.CalculateScore(session.LatencyMs, session.LastSeen, session.PingsSent, session.PingsReceived, session.ConsecutiveFails)
		}

		// Send UDP keepalive / heartbeat ping
		hbPacket, err := onion.EncodeHeartbeat(onion.HeartbeatPing, n.ID.BoxPub, nowNano, uint16(n.ListenUDP), n.ID.GetAlias())
		if err == nil && n.conn != nil {
			_, err = n.conn.WriteToUDP(hbPacket[:], session.RemoteAddr)
			if err == nil {
				session.PingsSent++
				atomic.AddUint64(&n.Stats.HeartbeatsSent, 1)
				atomic.AddUint64(&n.Stats.PacketsSent, 1)
				atomic.AddUint64(&n.Stats.BytesSent, onion.PacketSize)
			}
		}
	}
	n.peersMu.Unlock()
}

// dhtMaintenanceLoop periodically refreshes the DHT routing table
func (n *Node) dhtMaintenanceLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-n.ctx.Done():
			return
		case <-ticker.C:
			n.refreshDHT()
		}
	}
}

// Lookup executes a full Kademlia α=3 iterative lookup for a 32-byte target across the distributed mesh
func (n *Node) Lookup(ctx context.Context, target [32]byte) []discovery.Contact {
	queryRPC := func(hopCtx context.Context, peer discovery.Contact, t [32]byte) ([]discovery.Contact, error) {
		if peer.RemoteAddr == nil || n.conn == nil {
			return nil, fmt.Errorf("peer has no remote address")
		}
		queryPacket, err := n.dht.CreateQuery(t)
		if err != nil {
			return nil, err
		}
		_, err = n.conn.WriteToUDP(queryPacket[:], peer.RemoteAddr)
		if err != nil {
			return nil, err
		}
		atomic.AddUint64(&n.Stats.DHTQueriesSent, 1)
		atomic.AddUint64(&n.Stats.PacketsSent, 1)
		atomic.AddUint64(&n.Stats.BytesSent, onion.PacketSize)

		select {
		case <-hopCtx.Done():
			return nil, hopCtx.Err()
		case <-time.After(120 * time.Millisecond):
			return n.dht.Table.Closest(t, 6), nil
		}
	}

	return n.dht.IterativeLookup(ctx, target, queryRPC)
}

// refreshDHT queries closest peers for a random target using iterative Kademlia lookup to keep buckets warm
func (n *Node) refreshDHT() {
	randomTarget := discovery.RandomKey()
	ctx, cancel := context.WithTimeout(n.ctx, 2*time.Second)
	defer cancel()
	_ = n.Lookup(ctx, randomTarget)
}

// drainAndDispatchMailbox drains pending encrypted packets for a reconnected peer and sends them over UDP.
func (n *Node) drainAndDispatchMailbox(peerHex string, remoteAddr *net.UDPAddr) int {
	if n.mailbox == nil || n.conn == nil || remoteAddr == nil {
		return 0
	}

	dispatched := n.mailbox.DrainToSocket(peerHex, n.conn, remoteAddr)
	if dispatched > 0 {
		atomic.AddUint64(&n.Stats.PacketsSent, uint64(dispatched))
		atomic.AddUint64(&n.Stats.BytesSent, uint64(dispatched*onion.PacketSize))
		log.Printf("[ZothNet Mailbox] Dispatched %d stored encrypted packet(s) to reconnected peer %s @ %s",
			dispatched, shortPrefix(peerHex, 10), remoteAddr.String())
	}
	return dispatched
}

// SubscribeTopic subscribes this node to messages broadcast on a decentralized channel (e.g. 'general', 'dev', 'trade').
func (n *Node) SubscribeTopic(topic string) (chan TopicMessage, error) {
	if n.topics == nil {
		return nil, errors.New("topics engine not initialized")
	}
	return n.topics.Subscribe(topic)
}

// UnsubscribeTopic removes a channel subscription from a topic.
func (n *Node) UnsubscribeTopic(topic string, ch chan TopicMessage) {
	if n.topics != nil {
		n.topics.Unsubscribe(topic, ch)
	}
}

// PublishTopic publishes an ambiently signed message to a mesh topic channel.
func (n *Node) PublishTopic(topic string, payload []byte) error {
	if n.topics == nil {
		return errors.New("topics engine not initialized")
	}
	return n.topics.Publish(topic, payload)
}

// GetSubscribedTopics returns a sorted list of topics with active local listeners.
func (n *Node) GetSubscribedTopics() []string {
	if n.topics == nil {
		return nil
	}
	return n.topics.GetSubscribedTopics()
}

// Topics returns the node's GossipSub topic engine.
func (n *Node) Topics() *TopicEngine {
	return n.topics
}

// Mailbox returns the node's store-and-forward mailbox instance.
func (n *Node) Mailbox() *Mailbox {
	return n.mailbox
}

// StoreInMailbox queues an encrypted onion packet into this node's mailbox for an offline peer.
func (n *Node) StoreInMailbox(destID string, packet onion.RawPacket) error {
	if n.mailbox == nil {
		return errors.New("mailbox not initialized")
	}
	return n.mailbox.Store(destID, packet)
}

// Names returns the sovereign .zoth Name Service (ZNS) registry.
func (n *Node) Names() *names.Registry {
	return n.names
}

// RegisterDomain registers or updates a .zoth sovereign domain and broadcasts it to #names topic.
func (n *Node) RegisterDomain(domain, targetRoute string) (*names.NameRecord, error) {
	if n.names == nil {
		return nil, errors.New("names registry not initialized")
	}
	rec, err := n.names.Register(domain, targetRoute)
	if err != nil {
		return nil, err
	}
	// Broadcast announcement to #names GossipSub channel
	if n.topics != nil {
		payload, err := json.Marshal(rec)
		if err == nil {
			_ = n.PublishTopic("names", payload)
		}
	}
	return rec, nil
}

// namesSyncLoop listens for domain announcements on #names GossipSub channel
func (n *Node) namesSyncLoop() {
	select {
	case <-time.After(1 * time.Second):
	case <-n.ctx.Done():
		return
	}
	ch, err := n.SubscribeTopic("names")
	if err != nil {
		log.Printf("[ZothNet Names] Could not subscribe to #names: %v", err)
		return
	}
	defer n.UnsubscribeTopic("names", ch)

	for {
		select {
		case <-n.ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			if n.names != nil && len(msg.Payload) > 0 {
				if _, err := n.names.IngestGossip(msg.Payload); err != nil {
					// Drop invalid or tampered domain announcements
					continue
				}
			}
		}
	}
}

// Storage returns the node's content-addressable block store
func (n *Node) Storage() *storage.BlockStore {
	return n.storage
}

// StoreBlock saves a raw data slice into CAS and announces the CID over topic #blocks
func (n *Node) StoreBlock(data []byte) (*storage.Block, error) {
	if n.storage == nil {
		return nil, errors.New("block store not initialized")
	}
	blk, err := n.storage.PutBlock(data)
	if err != nil {
		return nil, err
	}
	// Announce block CID to mesh peers over topic #blocks
	if n.topics != nil {
		announcement := map[string]interface{}{
			"type":      "block_announce",
			"cid":       blk.CID,
			"size":      blk.Size,
			"node_id":   n.ID.NodeID(),
			"timestamp": time.Now().Unix(),
		}
		if p, err := json.Marshal(announcement); err == nil {
			_ = n.PublishTopic("blocks", p)
		}
	}
	return blk, nil
}

type blockTopicWire struct {
	Type         string `json:"type"`                     // "block_announce", "block_query", "block_data"
	CID          string `json:"cid"`                      // zoth:blk:<hex>
	Size         int    `json:"size,omitempty"`
	NodeID       string `json:"node_id,omitempty"`
	RequesterPub string `json:"requester_pub,omitempty"` // Hex BoxPub
	Data         string `json:"data,omitempty"`          // Base64 block data
	Timestamp    int64  `json:"timestamp"`
}

func (n *Node) handleDirectFileChunk(senderHex string, remoteAddr *net.UDPAddr, content []byte) {
	if len(content) < 2 {
		return
	}
	action := content[0]
	cidLen := int(content[1])
	if len(content) < 2+cidLen {
		return
	}
	cid := string(content[2 : 2+cidLen])

	switch action {
	case 0x01: // ActionBlockReq
		if n.storage != nil && n.storage.HasBlock(cid) {
			data, _, err := n.storage.GetBlock(cid)
			if err == nil {
				n.sendDirectBlock(senderHex, cid, data)
			}
		}
	case 0x02: // ActionBlockResp
		data := content[2+cidLen:]
		if storage.ComputeBlockCID(data) == cid {
			if n.storage != nil {
				_, _ = n.storage.PutBlock(data)
			}
			n.notifyBlockWaiters(cid, data)
		}
	}
}

func (n *Node) notifyBlockWaiters(cid string, data []byte) {
	n.blockWaitMu.Lock()
	waiters, exists := n.blockWaiters[cid]
	if exists {
		for _, w := range waiters {
			select {
			case w <- data:
			default:
			}
		}
		delete(n.blockWaiters, cid)
	}
	n.blockWaitMu.Unlock()
}

func (n *Node) sendDirectBlock(destPubHex string, cid string, data []byte) {
	cleanPub := strings.TrimPrefix(destPubHex, "zoth:")
	pubBytes, err := hex.DecodeString(cleanPub)
	if err != nil || len(pubBytes) != 32 {
		return
	}
	var destPub [32]byte
	copy(destPub[:], pubBytes)

	n.peersMu.RLock()
	session, exists := n.peers[cleanPub]
	var remoteAddr *net.UDPAddr
	var sharedKey [32]byte
	if exists {
		remoteAddr = session.RemoteAddr
		sharedKey = session.ActiveAEADKey()
	}
	n.peersMu.RUnlock()

	if remoteAddr == nil {
		if n.dht != nil && n.dht.Table != nil {
			contact, found := n.dht.Table.GetByHex(cleanPub)
			if found && contact != nil && contact.RemoteAddr != nil {
				remoteAddr = contact.RemoteAddr
				if computed, err := crypto.DerivePairwiseAEADKey(n.ID.BoxPriv, destPub, n.ID.BoxPub); err == nil {
					sharedKey = computed
				}
			}
		}
	}

	if remoteAddr == nil {
		return
	}

	cidBytes := []byte(cid)
	payload := make([]byte, 2+len(cidBytes)+len(data))
	payload[0] = 0x02 // ActionBlockResp
	payload[1] = byte(len(cidBytes))
	copy(payload[2:2+len(cidBytes)], cidBytes)
	copy(payload[2+len(cidBytes):], data)

	pkt, err := onion.EncodeDirectData(n.ID.BoxPub, sharedKey, onion.SubtypeFile, payload)
	if err == nil && n.conn != nil {
		_, _ = n.conn.WriteToUDP(pkt[:], remoteAddr)
	}
}

// blocksSyncLoop listens for block announcements and queries on #blocks GossipSub channel
func (n *Node) blocksSyncLoop() {
	select {
	case <-time.After(1 * time.Second):
	case <-n.ctx.Done():
		return
	}
	ch, err := n.SubscribeTopic("blocks")
	if err != nil {
		log.Printf("[ZothNet Storage] Could not subscribe to #blocks: %v", err)
		return
	}
	defer n.UnsubscribeTopic("blocks", ch)

	for {
		select {
		case <-n.ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			if len(msg.Payload) == 0 {
				continue
			}
			var wire blockTopicWire
			if err := json.Unmarshal(msg.Payload, &wire); err != nil {
				continue
			}

			switch wire.Type {
			case "block_data":
				if wire.CID != "" && wire.Data != "" {
					raw, err := base64.StdEncoding.DecodeString(wire.Data)
					if err == nil && storage.ComputeBlockCID(raw) == wire.CID {
						if n.storage != nil {
							_, _ = n.storage.PutBlock(raw)
						}
						n.notifyBlockWaiters(wire.CID, raw)
					}
				}
			case "block_query":
				if wire.CID != "" && wire.NodeID != n.ID.NodeID() {
					if n.storage != nil && n.storage.HasBlock(wire.CID) {
						data, _, err := n.storage.GetBlock(wire.CID)
						if err == nil {
							if len(data) <= 900 {
								resp := blockTopicWire{
									Type:      "block_data",
									CID:       wire.CID,
									Data:      base64.StdEncoding.EncodeToString(data),
									NodeID:    n.ID.NodeID(),
									Timestamp: time.Now().Unix(),
								}
								if b, err := json.Marshal(resp); err == nil {
									_ = n.PublishTopic("blocks", b)
								}
							}
							if wire.RequesterPub != "" {
								n.sendDirectBlock(wire.RequesterPub, wire.CID, data)
							}
						}
					}
				}
			}
		}
	}
}

// FetchBlock retrieves a block from local storage or requests it from the mesh swarm
func (n *Node) FetchBlock(cid string, timeout time.Duration) ([]byte, error) {
	if n.storage == nil {
		return nil, errors.New("storage not initialized")
	}
	if data, _, err := n.storage.GetBlock(cid); err == nil {
		return data, nil
	}

	ch := make(chan []byte, 1)
	n.blockWaitMu.Lock()
	n.blockWaiters[cid] = append(n.blockWaiters[cid], ch)
	n.blockWaitMu.Unlock()

	defer func() {
		n.blockWaitMu.Lock()
		waiters := n.blockWaiters[cid]
		var remaining []chan []byte
		for _, w := range waiters {
			if w != ch {
				remaining = append(remaining, w)
			}
		}
		if len(remaining) == 0 {
			delete(n.blockWaiters, cid)
		} else {
			n.blockWaiters[cid] = remaining
		}
		n.blockWaitMu.Unlock()
	}()

	// 1. Broadcast query on topic #blocks
	if n.topics != nil {
		query := blockTopicWire{
			Type:         "block_query",
			CID:          cid,
			NodeID:       n.ID.NodeID(),
			RequesterPub: hex.EncodeToString(n.ID.BoxPub[:]),
			Timestamp:    time.Now().Unix(),
		}
		if qBytes, err := json.Marshal(query); err == nil {
			_ = n.PublishTopic("blocks", qBytes)
		}
	}

	// 2. Also directly ping known connected peers with SubtypeFile ActionBlockReq
	reqPayload := make([]byte, 2+len(cid))
	reqPayload[0] = 0x01 // ActionBlockReq
	reqPayload[1] = byte(len(cid))
	copy(reqPayload[2:], []byte(cid))

	n.peersMu.RLock()
	peersCopy := make([]*PeerSession, 0, len(n.peers))
	for _, p := range n.peers {
		peersCopy = append(peersCopy, p)
	}
	n.peersMu.RUnlock()

	for _, p := range peersCopy {
		if p.RemoteAddr != nil {
			if pkt, err := onion.EncodeDirectData(n.ID.BoxPub, p.ActiveAEADKey(), onion.SubtypeFile, reqPayload); err == nil && n.conn != nil {
				_, _ = n.conn.WriteToUDP(pkt[:], p.RemoteAddr)
			}
		}
	}

	select {
	case data := <-ch:
		return data, nil
	case <-time.After(timeout):
		return nil, storage.ErrBlockNotFound
	case <-n.ctx.Done():
		return nil, n.ctx.Err()
	}
}

// FetchManifestSwarm coordinates parallel multi-peer block retrieval for an entire FileManifest
func (n *Node) FetchManifestSwarm(ctx context.Context, manifest *storage.FileManifest, onProgress func(storage.SwarmProgress)) ([]byte, error) {
	if n.storage == nil {
		return nil, errors.New("storage engine not initialized")
	}
	scheduler := storage.NewSwarmScheduler(n.storage, 6)

	fetchBlock := func(bCtx context.Context, cid string) ([]byte, error) {
		return n.FetchBlock(cid, 2500*time.Millisecond)
	}

	return scheduler.FetchManifestParallel(ctx, manifest, fetchBlock, onProgress)
}

// SetAlias dynamically updates this node's alias and broadcasts keepalive probes to peers.
func (n *Node) SetAlias(newAlias string) error {
	if err := n.ID.SetAlias(newAlias); err != nil {
		return err
	}
	n.sendKeepaliveProbes()
	return nil
}

// RotateAlias dynamically randomizes this node's alias to a fresh stealth pseudonym.
func (n *Node) RotateAlias() (string, error) {
	alias, err := n.ID.RotateStealthAlias()
	if err != nil {
		return "", err
	}
	n.sendKeepaliveProbes()
	return alias, nil
}

// Nearby returns the node's Nearby Wi-Fi / P2P / mDNS / LAN peer manager.
func (n *Node) Nearby() *discovery.NearbyManager {
	return n.nearby
}

// SignedPresenceBeacon generates a fresh Ed25519-signed presence TXT payload for
// Wi-Fi Direct DNS-SD, Android NSD/mDNS, and peer discovery announcements.
func (n *Node) SignedPresenceBeacon() (*discovery.PresenceTXT, error) {
	if n.ID == nil {
		return nil, errors.New("node identity not initialized")
	}
	return discovery.SignPresenceTXT(n.ID, n.ListenUDP)
}

// GetNearbySnapshot returns the unified nearby Wi-Fi radar snapshot synced with live mesh sessions.
func (n *Node) GetNearbySnapshot() discovery.NearbySnapshot {
	if n.nearby == nil {
		return discovery.NearbySnapshot{Peers: []discovery.NearbyPeer{}, UpdatedAt: time.Now()}
	}
	n.peersMu.RLock()
	for hexKey, sess := range n.peers {
		connected := sess.RemoteAddr != nil && time.Since(sess.LastSeen) < 2*time.Minute
		n.nearby.SyncMeshConnection(hexKey, connected, sess.LatencyMs, sess.HandshakeVerified)
	}
	n.peersMu.RUnlock()

	localBeacon, _ := n.SignedPresenceBeacon()
	snap := n.nearby.Snapshot(localBeacon)
	if n.ID != nil {
		for i := range snap.Peers {
			p := &snap.Peers[i]
			if p.BoxPubHex != "" {
				p.SafetyNumber = identity.SafetyNumberForKeys(p.SignPubHex, p.BoxPubHex)
				p.PairwiseSafetyNumber = identity.PairwiseSafetyNumber(n.ID.SignPubHex, n.ID.BoxPubHex, p.SignPubHex, p.BoxPubHex)
			}
		}
	}
	return snap
}

// IsMeshActive reports whether nearby mesh beaconing and active discovery are enabled.
func (n *Node) IsMeshActive() bool {
	if n == nil {
		return false
	}
	return !n.meshPaused.Load()
}

// SetMeshActive pauses or resumes active nearby discovery sweeps & beaconing.
func (n *Node) SetMeshActive(active bool) bool {
	if n == nil {
		return false
	}
	n.meshPaused.Store(!active)
	if active {
		n.TriggerNearbyScan()
	}
	return !n.meshPaused.Load()
}

// IngestNearbyPeer validates and merges a nearby Wi-Fi/P2P/mDNS/LAN peer (e.g., from Android's
// WifiP2pManager/NsdManager/WifiManager bridge or local mDNS) and initiates encrypted mesh reachability
// automatically when an IP:Port endpoint is known.
func (n *Node) IngestNearbyPeer(req discovery.NearbyInjectRequest) (*discovery.NearbyPeer, error) {
	if n.nearby == nil {
		return nil, errors.New("nearby manager unavailable")
	}
	peer, err := n.nearby.Ingest(req)
	if err != nil {
		return nil, err
	}

	// Automatically bridge reachable nearby Wi-Fi peers into the active mesh routing table!
	if peer.IP != "" && peer.Port > 0 {
		endpoint := net.JoinHostPort(peer.IP, strconv.Itoa(peer.Port))
		udpAddr, resolveErr := net.ResolveUDPAddr("udp4", endpoint)
		if resolveErr == nil {
			if len(peer.BoxPubHex) == 64 {
				if pubBytes, decErr := hex.DecodeString(peer.BoxPubHex); decErr == nil && len(pubBytes) == 32 {
					var peerBox [32]byte
					copy(peerBox[:], pubBytes)
					if !bytes.Equal(peerBox[:], n.ID.BoxPub[:]) {
						shared, keyErr := crypto.DerivePairwiseAEADKey(n.ID.BoxPriv, peerBox, n.ID.BoxPub)
						if keyErr == nil {
							now := time.Now()
							needHandshake := false
							n.peersMu.Lock()
							existing, ok := n.peers[peer.BoxPubHex]
							if !ok {
								sess := &PeerSession{
									NodeID:     "zoth:" + peer.BoxPubHex,
									BoxPub:     peerBox,
									Alias:      peer.Alias,
									RemoteAddr: udpAddr,
									SharedKey:  shared,
									Transport:  peer.Transport,
									LastSeen:   now,
									Score:      60.0,
								}
								if len(peer.SignPubHex) == 64 {
									if spBytes, spErr := hex.DecodeString(peer.SignPubHex); spErr == nil && len(spBytes) == 32 {
										copy(sess.SignPub[:], spBytes)
									}
								}
								n.peers[peer.BoxPubHex] = sess
								needHandshake = true
							} else {
								existing.RemoteAddr = udpAddr
								existing.LastSeen = now
								if peer.Alias != "" {
									existing.Alias = peer.Alias
								}
								if !existing.HandshakeVerified {
									needHandshake = true
								}
							}
							n.dht.Table.AddOrUpdate(discovery.Contact{
								BoxPub:     peerBox,
								NodeID:     "zoth:" + peer.BoxPubHex,
								Alias:      peer.Alias,
								RemoteAddr: udpAddr,
								LastSeen:   now,
								Score:      60.0,
							})
							n.peersMu.Unlock()

							if needHandshake && n.conn != nil {
								go func(ep string) {
									_ = n.ConnectManual(ep)
								}(endpoint)
							}
						}
					}
				}
			} else if n.conn != nil {
				// IP:Port discovered (e.g. Wi-Fi Direct Group Owner 192.168.49.1:42069) before key exchange
				go func(ep string) {
					_ = n.ConnectManual(ep)
				}(endpoint)
			}
		}
	}

	return peer, nil
}

// ConnectNearbyPeer establishes an encrypted connection to a nearby Wi-Fi peer.
// If IP:Port is known, sends a signed beacon + forward-secret X25519 handshake immediately;
// if the peer is Wi-Fi Direct MAC-only, queues an Android P2P group connection.
func (n *Node) ConnectNearbyPeer(peerID, endpoint, deviceAddress string) (map[string]interface{}, error) {
	var peer *discovery.NearbyPeer
	if n.nearby != nil {
		for _, cand := range []string{peerID, endpoint, deviceAddress} {
			if strings.TrimSpace(cand) != "" {
				if found, ok := n.nearby.Get(cand); ok {
					peer = found
					break
				}
			}
		}
	}

	targetEndpoint := strings.TrimSpace(endpoint)
	targetMAC := strings.TrimSpace(deviceAddress)
	targetID := strings.TrimSpace(peerID)
	if peer != nil {
		if targetEndpoint == "" {
			targetEndpoint = peer.Endpoint
		}
		if targetMAC == "" {
			targetMAC = peer.DeviceAddress
		}
		if targetID == "" {
			targetID = peer.PeerID
		}
	}

	if targetEndpoint != "" {
		if err := n.ConnectManual(targetEndpoint); err != nil {
			return nil, err
		}
		return map[string]interface{}{
			"status":     "handshake_initiated",
			"peer_id":    targetID,
			"endpoint":   targetEndpoint,
			"encryption": "X25519-Ephemeral+Ed25519+ChaCha20-Poly1305",
		}, nil
	}

	if targetMAC != "" && n.nearby != nil {
		n.nearby.EnqueueP2PConnect(targetMAC)
		return map[string]interface{}{
			"status":         "wifi_direct_queued",
			"peer_id":        targetID,
			"device_address": targetMAC,
			"encryption":     "Pending Wi-Fi Direct Group -> X25519+ChaCha20-Poly1305",
		}, nil
	}

	return nil, errors.New("nearby peer has neither reachable IP:Port endpoint nor Wi-Fi Direct device_address")
}

// SendNearbyMessage sends a real ChaCha20-Poly1305 AEAD encrypted 1280-byte frame
// directly to a nearby Wi-Fi peer over UDP.
func (n *Node) SendNearbyMessage(peerID, endpoint, message string) (map[string]interface{}, error) {
	msg := strings.TrimSpace(message)
	if msg == "" {
		return nil, errors.New("message cannot be empty")
	}
	if n.conn == nil {
		return nil, errors.New("node UDP socket not active")
	}

	var peer *discovery.NearbyPeer
	if n.nearby != nil {
		for _, cand := range []string{peerID, endpoint} {
			if strings.TrimSpace(cand) != "" {
				if found, ok := n.nearby.Get(cand); ok {
					peer = found
					break
				}
			}
		}
	}

	cleanHex := identity.CleanNodeID(peerID)
	targetEndpoint := strings.TrimSpace(endpoint)
	if peer != nil {
		if cleanHex == "" || len(cleanHex) != 64 {
			cleanHex = peer.BoxPubHex
		}
		if targetEndpoint == "" {
			targetEndpoint = peer.Endpoint
		}
	}

	if len(cleanHex) != 64 {
		return nil, errors.New("nearby peer has no verified X25519 public key yet; connect first")
	}
	pubBytes, err := hex.DecodeString(cleanHex)
	if err != nil || len(pubBytes) != 32 {
		return nil, errors.New("invalid peer X25519 public key")
	}
	var destPub [32]byte
	copy(destPub[:], pubBytes)

	n.peersMu.RLock()
	sess, exists := n.peers[cleanHex]
	var remoteAddr *net.UDPAddr
	var aeadKey [32]byte
	var keyMode string
	if exists && sess.RemoteAddr != nil {
		addrCopy := *sess.RemoteAddr
		remoteAddr = &addrCopy
		aeadKey = sess.ActiveAEADKey()
		if sess.HasEphemeralKey {
			keyMode = "X25519-Ephemeral+HKDF-SHA256"
		} else {
			keyMode = "X25519-Pairwise+HKDF-SHA256"
		}
	}
	n.peersMu.RUnlock()

	if remoteAddr == nil {
		if targetEndpoint == "" {
			return nil, errors.New("nearby peer has no reachable Wi-Fi IP:Port endpoint yet")
		}
		resolved, err := net.ResolveUDPAddr("udp4", targetEndpoint)
		if err != nil {
			return nil, fmt.Errorf("invalid nearby endpoint: %w", err)
		}
		remoteAddr = resolved
		derived, err := crypto.DerivePairwiseAEADKey(n.ID.BoxPriv, destPub, n.ID.BoxPub)
		if err != nil {
			return nil, err
		}
		aeadKey = derived
		keyMode = "X25519-Pairwise+HKDF-SHA256"
	}

	pkt, err := onion.EncodeDirectData(n.ID.BoxPub, aeadKey, onion.SubtypeChat, []byte(msg))
	if err != nil {
		return nil, err
	}
	if _, err := n.conn.WriteToUDP(pkt[:], remoteAddr); err != nil {
		return nil, fmt.Errorf("udp transmit failed: %w", err)
	}
	atomic.AddUint64(&n.Stats.PacketsSent, 1)
	atomic.AddUint64(&n.Stats.BytesSent, onion.PacketSize)

	return map[string]interface{}{
		"status":       "sent_encrypted",
		"peer_id":      "zoth:" + cleanHex,
		"endpoint":     remoteAddr.String(),
		"cipher":       "ChaCha20-Poly1305-AEAD",
		"key_exchange": keyMode,
		"frame_bytes":  onion.PacketSize,
	}, nil
}

// TriggerNearbyScan fires immediate signed LAN/multicast beacons, mDNS queries,
// and notifies Android's WifiP2pManager/NsdManager/WifiManager bridge to rescan.
func (n *Node) TriggerNearbyScan() {
	if n.meshPaused.Load() {
		return
	}
	if n.beacon != nil {
		go n.beacon.BroadcastNow()
	}
	if n.mdns != nil {
		go n.mdns.TriggerQuery()
	}
	if n.nearby != nil {
		n.nearby.RequestScan()
	}
}

// CreatePeerInvite produces a compact Ed25519-signed zothnet://peer?... trust invite URI.
func (n *Node) CreatePeerInvite() (*identity.SignedPeerInvite, error) {
	if n == nil || n.ID == nil {
		return nil, errors.New("node identity unavailable")
	}
	ep := n.GetPublicEndpoint()
	if ep == "" {
		if ips := discovery.LocalIPv4s(); len(ips) > 0 {
			ep = net.JoinHostPort(ips[0], strconv.Itoa(n.ListenUDP))
		}
	}
	return identity.CreatePeerInvite(n.ID, ep, time.Now().UTC())
}

// ImportPeerInvite verifies an Ed25519-signed zothnet://peer?... URI, cryptographically
// pins the peer in the trust store, surfaces it in Nearby Mesh Radar, and initiates an
// encrypted handshake if a reachable endpoint is embedded.
func (n *Node) ImportPeerInvite(rawURI string) (*discovery.TrustedPeer, *discovery.NearbyPeer, error) {
	if n == nil || n.ID == nil || n.nearby == nil {
		return nil, nil, errors.New("node unavailable")
	}
	inv, err := identity.ParseAndVerifyPeerInvite(rawURI, time.Now().UTC())
	if err != nil {
		return nil, nil, err
	}
	if strings.EqualFold(inv.BoxPubHex, n.ID.BoxPubHex) {
		return nil, nil, errors.New("cannot import your own invite URI")
	}

	pairwiseSAS := identity.PairwiseSafetyNumber(n.ID.SignPubHex, n.ID.BoxPubHex, inv.SignPubHex, inv.BoxPubHex)
	pinned := n.nearby.PinTrustedPeer(discovery.TrustedPeer{
		PeerID:               inv.NodeID,
		ShortID:              inv.ShortID,
		BoxPubHex:            inv.BoxPubHex,
		SignPubHex:           inv.SignPubHex,
		Alias:                inv.Alias,
		Endpoint:             inv.Endpoint,
		Fingerprint:          inv.Fingerprint,
		SafetyNumber:         inv.SafetyNumber,
		PairwiseSafetyNumber: pairwiseSAS,
		PinnedAt:             time.Now().UTC(),
		VerifiedBy:           "ed25519_signed_invite",
	})

	ip := ""
	port := 0
	if inv.Endpoint != "" {
		if host, portStr, splitErr := net.SplitHostPort(inv.Endpoint); splitErr == nil {
			ip = host
			port, _ = strconv.Atoi(portStr)
		}
	}

	np, err := n.IngestNearbyPeer(discovery.NearbyInjectRequest{
		PeerID:      inv.NodeID,
		BoxPubHex:   inv.BoxPubHex,
		SignPubHex:  inv.SignPubHex,
		Fingerprint: inv.Fingerprint,
		Alias:       inv.Alias,
		IP:          ip,
		Port:        port,
		Transport:   discovery.TransportLanUDP,
		PreVerified: true,
	})
	if err != nil {
		return &pinned, nil, err
	}
	np.Trusted = true
	np.SafetyNumber = inv.SafetyNumber
	np.PairwiseSafetyNumber = pairwiseSAS
	return &pinned, np, nil
}
