package mesh

import (
	"bytes"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/1nc0gn30/zothnet/pkg/discovery"
	"github.com/1nc0gn30/zothnet/pkg/identity"
	"github.com/1nc0gn30/zothnet/pkg/onion"
	"github.com/1nc0gn30/zothnet/pkg/storage"
)

func getFreePort(t *testing.T) int {
	addr, err := net.ResolveUDPAddr("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	conn, err := net.ListenUDP("udp4", addr)
	if err != nil {
		t.Fatal(err)
	}
	port := conn.LocalAddr().(*net.UDPAddr).Port
	_ = conn.Close()
	return port
}

func TestMeshHeartbeatAndLatencyTracking(t *testing.T) {
	portA := getFreePort(t)
	portB := getFreePort(t)

	idA, _ := identity.Generate("LaptopBehindNAT")
	idB, _ := identity.Generate("RemoteAnchorNode")

	nodeA, err := NewNode(idA, portA)
	if err != nil {
		t.Fatal(err)
	}
	// Use high rate limit for testing
	nodeA.SetGuard(onion.NewGuardWithRate(1000))
	if err := nodeA.Start(); err != nil {
		t.Fatal(err)
	}
	defer nodeA.Stop()

	nodeB, err := NewNode(idB, portB)
	if err != nil {
		t.Fatal(err)
	}
	nodeB.SetGuard(onion.NewGuardWithRate(1000))
	if err := nodeB.Start(); err != nil {
		t.Fatal(err)
	}
	defer nodeB.Stop()

	// Connect NodeA (laptop behind NAT) to NodeB (remote anchor node)
	anchorEndpoint := fmt.Sprintf("127.0.0.1:%d", portB)
	if err := nodeA.ConnectManual(anchorEndpoint); err != nil {
		t.Fatalf("ConnectManual failed: %v", err)
	}

	// Wait for Heartbeat Ping & Pong exchange
	var peerBInfo *PeerInfo
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		peers := nodeA.GetPeers()
		for _, p := range peers {
			if p.Alias == idB.Alias {
				peerBInfo = &p
				break
			}
		}
		if peerBInfo != nil && peerBInfo.Score > 50.0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	if peerBInfo == nil {
		t.Fatalf("Node A failed to peer with remote anchor Node B")
	}

	// Verify latency tracking
	if peerBInfo.LatencyMs < 0 {
		t.Fatalf("Latency must be >= 0ms, got %d", peerBInfo.LatencyMs)
	}

	// Verify peer scoring
	if peerBInfo.Score <= 0 {
		t.Fatalf("Peer score must be positive, got %.2f", peerBInfo.Score)
	}

	// Verify NodeB has recorded NodeA's NAT address
	peersOnB := nodeB.GetPeers()
	var peerAOnB *PeerInfo
	for _, p := range peersOnB {
		if p.Alias == idA.Alias {
			peerAOnB = &p
			break
		}
	}
	if peerAOnB == nil {
		t.Fatalf("Node B should have registered inbound laptop NAT peer Node A")
	}
	if peerAOnB.Endpoint == "unknown" {
		t.Fatalf("Node B should have recorded remote UDP endpoint for Node A")
	}
}

func TestDistributedDHTPeerDiscovery(t *testing.T) {
	portA := getFreePort(t)
	portB := getFreePort(t)
	portC := getFreePort(t)

	idA, _ := identity.Generate("NodeA-Client")
	idB, _ := identity.Generate("NodeB-Anchor")
	idC, _ := identity.Generate("NodeC-RemotePeer")

	nodeA, _ := NewNode(idA, portA)
	nodeA.SetGuard(onion.NewGuardWithRate(1000))
	_ = nodeA.Start()
	defer nodeA.Stop()

	nodeB, _ := NewNode(idB, portB)
	nodeB.SetGuard(onion.NewGuardWithRate(1000))
	_ = nodeB.Start()
	defer nodeB.Stop()

	nodeC, _ := NewNode(idC, portC)
	nodeC.SetGuard(onion.NewGuardWithRate(1000))
	_ = nodeC.Start()
	defer nodeC.Stop()

	// 1. Link Node B and Node C
	_ = nodeB.ConnectManual(fmt.Sprintf("127.0.0.1:%d", portC))
	time.Sleep(100 * time.Millisecond)

	// Verify Node B knows Node C in DHT table
	_, found := nodeB.DHT().Table.Get(idC.BoxPub)
	if !found {
		t.Fatalf("Node B should have Node C in DHT routing table")
	}

	// 2. Node A connects ONLY to anchor Node B
	_ = nodeA.ConnectManual(fmt.Sprintf("127.0.0.1:%d", portB))

	// Node A should discover Node C via DHT query to Node B and automatically peer with Node C
	deadline := time.Now().Add(3 * time.Second)
	discovered := false
	for time.Now().Before(deadline) {
		peers := nodeA.GetPeers()
		for _, p := range peers {
			if p.Alias == idC.Alias {
				discovered = true
				break
			}
		}
		if discovered {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}

	if !discovered {
		t.Fatalf("Node A failed to discover Node C via distributed DHT routing through Node B")
	}
}

func TestSphinx3HopOnionMixnetDelivery(t *testing.T) {
	portOrigin := getFreePort(t)
	portR1 := getFreePort(t)
	portR2 := getFreePort(t)
	portR3 := getFreePort(t)
	portDest := getFreePort(t)

	idOrigin, _ := identity.Generate("Origin")
	idR1, _ := identity.Generate("MixnetRelay1")
	idR2, _ := identity.Generate("MixnetRelay2")
	idR3, _ := identity.Generate("MixnetRelay3")
	idDest, _ := identity.Generate("Destination")

	origin, _ := NewNode(idOrigin, portOrigin)
	origin.SetGuard(onion.NewGuardWithRate(1000))
	_ = origin.Start()
	defer origin.Stop()

	r1, _ := NewNode(idR1, portR1)
	r1.SetGuard(onion.NewGuardWithRate(1000))
	_ = r1.Start()
	defer r1.Stop()

	r2, _ := NewNode(idR2, portR2)
	r2.SetGuard(onion.NewGuardWithRate(1000))
	_ = r2.Start()
	defer r2.Stop()

	r3, _ := NewNode(idR3, portR3)
	r3.SetGuard(onion.NewGuardWithRate(1000))
	_ = r3.Start()
	defer r3.Stop()

	dest, _ := NewNode(idDest, portDest)
	dest.SetGuard(onion.NewGuardWithRate(1000))
	_ = dest.Start()
	defer dest.Stop()

	// Interconnect the mixnet relay mesh:
	// Origin connects to all 3 mixnet relays
	_ = origin.ConnectManual(fmt.Sprintf("127.0.0.1:%d", portR1))
	_ = origin.ConnectManual(fmt.Sprintf("127.0.0.1:%d", portR2))
	_ = origin.ConnectManual(fmt.Sprintf("127.0.0.1:%d", portR3))

	// All relays connect to each other and to destination
	_ = r1.ConnectManual(fmt.Sprintf("127.0.0.1:%d", portR2))
	_ = r1.ConnectManual(fmt.Sprintf("127.0.0.1:%d", portR3))
	_ = r1.ConnectManual(fmt.Sprintf("127.0.0.1:%d", portDest))

	_ = r2.ConnectManual(fmt.Sprintf("127.0.0.1:%d", portR1))
	_ = r2.ConnectManual(fmt.Sprintf("127.0.0.1:%d", portR3))
	_ = r2.ConnectManual(fmt.Sprintf("127.0.0.1:%d", portDest))

	_ = r3.ConnectManual(fmt.Sprintf("127.0.0.1:%d", portR1))
	_ = r3.ConnectManual(fmt.Sprintf("127.0.0.1:%d", portR2))
	_ = r3.ConnectManual(fmt.Sprintf("127.0.0.1:%d", portDest))

	time.Sleep(300 * time.Millisecond)

	// Verify route selection on Origin: it should select 3 relays
	hops, firstRelay, err := origin.SelectOnionRoute(idDest.BoxPub, 3)
	if err != nil {
		t.Fatalf("SelectOnionRoute failed: %v", err)
	}
	// 3 relays + destination = 4 hops
	if len(hops) != 4 {
		t.Fatalf("Expected 4 hops in 3-relay onion path, got %d", len(hops))
	}
	if firstRelay == nil {
		t.Fatalf("First relay must not be nil")
	}

	// Subscribe on Destination to receive shielded incoming onion message
	destSub := dest.Subscribe()

	secretText := "Sphinx mixnet sovereign multi-hop encrypted packet delivery test!"
	err = origin.SendMessage(idDest.NodeID(), secretText)
	if err != nil {
		t.Fatalf("SendMessage failed: %v", err)
	}

	select {
	case evt := <-destSub:
		if evt.Content != secretText {
			t.Fatalf("Message content mismatch: expected '%s', got '%s'", secretText, evt.Content)
		}
		if !evt.IsOnion {
			t.Fatalf("Expected message to be flagged IsOnion=true")
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("Timed out waiting for 3-hop onion packet to arrive at destination")
	}
}

func TestPeerScoringSelectionOptimization(t *testing.T) {
	portOrigin := getFreePort(t)
	portFast := getFreePort(t)
	portSlow := getFreePort(t)

	idOrigin, _ := identity.Generate("OriginNode")
	idFast, _ := identity.Generate("FastRelay")
	idSlow, _ := identity.Generate("SlowRelay")
	idDest, _ := identity.Generate("TargetDest")

	origin, _ := NewNode(idOrigin, portOrigin)
	origin.SetGuard(onion.NewGuardWithRate(1000))
	_ = origin.Start()
	defer origin.Stop()

	fastRelay, _ := NewNode(idFast, portFast)
	fastRelay.SetGuard(onion.NewGuardWithRate(1000))
	_ = fastRelay.Start()
	defer fastRelay.Stop()

	slowRelay, _ := NewNode(idSlow, portSlow)
	slowRelay.SetGuard(onion.NewGuardWithRate(1000))
	_ = slowRelay.Start()
	defer slowRelay.Stop()

	_ = origin.ConnectManual(fmt.Sprintf("127.0.0.1:%d", portFast))
	_ = origin.ConnectManual(fmt.Sprintf("127.0.0.1:%d", portSlow))

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		origin.peersMu.RLock()
		_, hasFast := origin.peers[idFast.BoxPubHex]
		_, hasSlow := origin.peers[idSlow.BoxPubHex]
		origin.peersMu.RUnlock()
		if hasFast && hasSlow {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}

	// Manually set fast relay to have high score & low latency, and slow relay to have low score & high latency
	origin.peersMu.Lock()
	if fastSession, ok := origin.peers[idFast.BoxPubHex]; ok {
		fastSession.LatencyMs = 12
		fastSession.Score = 95.0
	}
	if slowSession, ok := origin.peers[idSlow.BoxPubHex]; ok {
		slowSession.LatencyMs = 280
		slowSession.Score = 40.0
	}
	origin.peersMu.Unlock()

	// Select single best relay
	hops, bestRelay, err := origin.SelectOnionRoute(idDest.BoxPub, 1)
	if err != nil {
		t.Fatalf("SelectOnionRoute failed: %v", err)
	}

	if len(hops) != 2 { // 1 relay + dest
		t.Fatalf("Expected 2 hops, got %d", len(hops))
	}

	if bestRelay.Alias != "FastRelay" {
		t.Fatalf("Expected highest scoring peer FastRelay to be selected first, got %s (Score: %.1f)", bestRelay.Alias, bestRelay.Score)
	}
}

func TestP2PBlockSwarmExchange(t *testing.T) {
	portA := getFreePort(t)
	portB := getFreePort(t)

	idA, err := identity.Generate("SeederNode")
	if err != nil {
		t.Fatal(err)
	}
	idB, err := identity.Generate("LeecherNode")
	if err != nil {
		t.Fatal(err)
	}

	nodeA, err := NewNode(idA, portA)
	if err != nil {
		t.Fatal(err)
	}
	bsA, err := storage.NewBlockStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	nodeA.storage = bsA
	nodeA.SetGuard(onion.NewGuardWithRate(1000))
	if err := nodeA.Start(); err != nil {
		t.Fatal(err)
	}
	defer nodeA.Stop()

	nodeB, err := NewNode(idB, portB)
	if err != nil {
		t.Fatal(err)
	}
	bsB, err := storage.NewBlockStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	nodeB.storage = bsB
	nodeB.SetGuard(onion.NewGuardWithRate(1000))
	if err := nodeB.Start(); err != nil {
		t.Fatal(err)
	}
	defer nodeB.Stop()

	// Connect node B to node A
	if err := nodeB.ConnectManual(fmt.Sprintf("127.0.0.1:%d", portA)); err != nil {
		t.Fatalf("ConnectManual failed: %v", err)
	}

	// Give time for handshake and topic loops to initialize
	time.Sleep(1200 * time.Millisecond)

	// Seed block on Node A
	rawBlock := []byte("ZOTHNET_CAS_MERKLE_SWARM_INTEGRITY_VERIFICATION_PAYLOAD_CHUNK_0")
	blk, err := nodeA.StoreBlock(rawBlock)
	if err != nil {
		t.Fatalf("nodeA.StoreBlock failed: %v", err)
	}

	if !nodeA.Storage().HasBlock(blk.CID) {
		t.Fatalf("Expected nodeA to have block %s", blk.CID)
	}
	if nodeB.Storage().HasBlock(blk.CID) {
		t.Fatalf("Expected nodeB to NOT have block %s before swarm pull", blk.CID)
	}

	// Node B fetches block over P2P mesh
	fetched, err := nodeB.FetchBlock(blk.CID, 4*time.Second)
	if err != nil {
		t.Fatalf("nodeB.FetchBlock failed: %v", err)
	}

	if !bytes.Equal(fetched, rawBlock) {
		t.Fatalf("Fetched block content mismatch: got %q, want %q", string(fetched), string(rawBlock))
	}

	if !nodeB.Storage().HasBlock(blk.CID) {
		t.Fatalf("Expected nodeB to have persisted block %s in local CAS", blk.CID)
	}
}

func TestNearbyWifiInjectHandshakeAndEncryptedAEADMessage(t *testing.T) {
	portA := getFreePort(t)
	portB := getFreePort(t)

	idA, err := identity.Generate("Cipher-Alpha")
	if err != nil {
		t.Fatal(err)
	}
	idB, err := identity.Generate("Vortex-Bravo")
	if err != nil {
		t.Fatal(err)
	}

	nodeA, err := NewNode(idA, portA)
	if err != nil {
		t.Fatal(err)
	}
	nodeA.SetGuard(onion.NewGuardWithRate(1000))
	if err := nodeA.Start(); err != nil {
		t.Fatal(err)
	}
	defer nodeA.Stop()

	nodeB, err := NewNode(idB, portB)
	if err != nil {
		t.Fatal(err)
	}
	nodeB.SetGuard(onion.NewGuardWithRate(1000))
	if err := nodeB.Start(); err != nil {
		t.Fatal(err)
	}
	defer nodeB.Stop()

	// 1. Generate Node B's real Ed25519-signed presence beacon (as broadcast over Wi-Fi Direct DNS-SD)
	beaconB, err := nodeB.SignedPresenceBeacon()
	if err != nil {
		t.Fatalf("SignedPresenceBeacon failed: %v", err)
	}

	// 2. Reject a forged/tampered nearby Wi-Fi injection
	if _, err := nodeA.IngestNearbyPeer(discovery.NearbyInjectRequest{
		BoxPubHex:       beaconB.BoxPubHex,
		SignPubHex:      beaconB.SignPubHex,
		Fingerprint:     beaconB.Fingerprint,
		Alias:           "Tampered-Imposter",
		IP:              "127.0.0.1",
		Port:            portB,
		Transport:       discovery.TransportWifiDirect,
		RSSI:            -46,
		BeaconVersion:   beaconB.Version,
		BeaconTimestamp: beaconB.Timestamp,
		BeaconNonce:     beaconB.Nonce,
		BeaconSignature: beaconB.Signature,
	}); err == nil {
		t.Fatalf("expected tampered nearby Wi-Fi beacon to be rejected")
	}

	// 3. Inject genuine signed Wi-Fi Direct discovery into Node A -> auto-triggers X25519 handshake!
	ingested, err := nodeA.IngestNearbyPeer(discovery.NearbyInjectRequest{
		BoxPubHex:       beaconB.BoxPubHex,
		SignPubHex:      beaconB.SignPubHex,
		Fingerprint:     beaconB.Fingerprint,
		Alias:           beaconB.Alias,
		DeviceAddress:   "02:aa:bb:cc:dd:ee",
		IP:              "127.0.0.1",
		Port:            portB,
		Transport:       discovery.TransportWifiDirect,
		RSSI:            -44,
		BeaconVersion:   beaconB.Version,
		BeaconTimestamp: beaconB.Timestamp,
		BeaconNonce:     beaconB.Nonce,
		BeaconSignature: beaconB.Signature,
	})
	if err != nil {
		t.Fatalf("valid nearby Wi-Fi Direct inject failed: %v", err)
	}
	if !ingested.CryptoVerified {
		t.Fatalf("expected ingested peer to be CryptoVerified=true")
	}

	// 4. Wait for real forward-secret X25519+Ed25519 handshake completion on Node A
	deadline := time.Now().Add(3 * time.Second)
	handshakeOK := false
	for time.Now().Before(deadline) {
		snap := nodeA.GetNearbySnapshot()
		for _, p := range snap.Peers {
			if p.BoxPubHex == idB.BoxPubHex && p.HandshakeDone && p.Connected {
				handshakeOK = true
				break
			}
		}
		if handshakeOK {
			break
		}
		time.Sleep(40 * time.Millisecond)
	}
	if !handshakeOK {
		t.Fatalf("expected forward-secret X25519 handshake to complete over Wi-Fi UDP")
	}

	// 5. Subscribe on Node B and send real ChaCha20-Poly1305 AEAD message from Node A
	subB := nodeB.Subscribe()
	defer nodeB.Unsubscribe(subB)

	secretMsg := "Encrypted Wi-Fi Direct AEAD payload verified end-to-end!"
	res, err := nodeA.SendNearbyMessage(idB.NodeID(), "", secretMsg)
	if err != nil {
		t.Fatalf("SendNearbyMessage failed: %v", err)
	}
	if res["cipher"] != "ChaCha20-Poly1305-AEAD" {
		t.Fatalf("unexpected cipher suite: %v", res["cipher"])
	}

	select {
	case evt := <-subB:
		if evt.Content != secretMsg {
			t.Fatalf("decrypted message mismatch: got %q, want %q", evt.Content, secretMsg)
		}
		if evt.FromID != idA.NodeID() {
			t.Fatalf("unexpected sender ID: got %q, want %q", evt.FromID, idA.NodeID())
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for AEAD-encrypted nearby message on Node B")
	}

	// 6. Verify tampered ChaCha20-Poly1305 direct frame is silently dropped by Node B
	var wrongKey [32]byte
	for i := range wrongKey {
		wrongKey[i] = byte(i + 9)
	}
	tamperedFrame, err := onion.EncodeDirectData(idA.BoxPub, wrongKey, onion.SubtypeChat, []byte("FORGED-PACKET"))
	if err != nil {
		t.Fatal(err)
	}
	tamperedFrame[65] ^= 0xFF
	addrB, _ := net.ResolveUDPAddr("udp4", fmt.Sprintf("127.0.0.1:%d", portB))
	_, _ = nodeA.conn.WriteToUDP(tamperedFrame[:], addrB)

	select {
	case unexpected := <-subB:
		t.Fatalf("Node B must reject tampered AEAD packet, but delivered: %+v", unexpected)
	case <-time.After(250 * time.Millisecond):
		// Good: tampered packet rejected by Poly1305 tag check!
	}
}
