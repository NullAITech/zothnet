package discovery

import (
	"context"
	"crypto/rand"
	"io"
	"net"
	"sync"
	"time"

	"github.com/1nc0gn30/zothnet/pkg/identity"
	"github.com/1nc0gn30/zothnet/pkg/onion"
)

// DefaultBeaconPort is the default UDP port for zero-config mesh discovery.
const DefaultBeaconPort = 42069

// MulticastGroupIP is the ZothNet local LAN/Wi-Fi multicast discovery group.
// Complements 255.255.255.255 when routers or Android APs filter limited broadcast.
const MulticastGroupIP = "239.42.69.1"

// DiscoveredPeer represents a peer discovered over LAN broadcast or nearby Wi-Fi.
type DiscoveredPeer struct {
	NodeID     string
	BoxPub     [32]byte
	SignPub    [32]byte
	Alias      string
	RemoteAddr *net.UDPAddr
	Transport  string
	Verified   bool
	LastSeen   time.Time
}

// Broadcaster sends periodic Ed25519-signed discovery beacons to LAN broadcast,
// per-interface Wi-Fi/P2P subnet broadcast, and ZothNet multicast addresses.
type Broadcaster struct {
	id     *identity.Identity
	port   int
	ctx    context.Context
	cancel context.CancelFunc
	mu     sync.Mutex
}

// NewBroadcaster creates a new signed LAN/Wi-Fi beacon broadcaster.
func NewBroadcaster(id *identity.Identity, port int) *Broadcaster {
	if port <= 0 {
		port = DefaultBeaconPort
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Broadcaster{
		id:     id,
		port:   port,
		ctx:    ctx,
		cancel: cancel,
	}
}

// Start initiates outbound signed beacon broadcasting.
func (b *Broadcaster) Start() {
	go b.loop()
}

// Stop terminates outbound beacon broadcasting.
func (b *Broadcaster) Stop() {
	b.cancel()
}

// BroadcastNow triggers an immediate signed beacon burst across all active Wi-Fi/LAN interfaces.
func (b *Broadcaster) BroadcastNow() {
	b.broadcastOnce()
}

func (b *Broadcaster) loop() {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	// Initial immediate broadcast
	b.broadcastOnce()

	for {
		select {
		case <-b.ctx.Done():
			return
		case <-ticker.C:
			b.broadcastOnce()
		}
	}
}

func (b *Broadcaster) broadcastOnce() {
	if b.id == nil {
		return
	}

	var nonce [16]byte
	if _, err := io.ReadFull(rand.Reader, nonce[:]); err != nil {
		return
	}

	beaconPacket, err := onion.EncodeSignedBeacon(
		b.id.SignPriv,
		b.id.BoxPub,
		uint16(b.port),
		b.id.GetAlias(),
		time.Now().Unix(),
		nonce,
	)
	if err != nil {
		return
	}

	// Ephemeral UDP socket to send broadcast & multicast
	conn, err := net.ListenUDP("udp4", nil)
	if err != nil {
		return
	}
	defer conn.Close()

	targets := b.getBroadcastTargets()
	for _, target := range targets {
		_, _ = conn.WriteToUDP(beaconPacket[:], target)
	}
}

func (b *Broadcaster) getBroadcastTargets() []*net.UDPAddr {
	return GetBroadcastTargets(b.port)
}
