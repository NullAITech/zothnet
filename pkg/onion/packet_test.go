package onion

import (
	"bytes"
	"net"
	"testing"
	"time"

	"github.com/1nc0gn30/zothnet/pkg/crypto"
	"github.com/1nc0gn30/zothnet/pkg/identity"
)

func TestHeartbeatEncodeDecode(t *testing.T) {
	node, err := identity.Generate("HeartbeatNode")
	if err != nil {
		t.Fatal(err)
	}

	sendTime := time.Now().UnixNano()
	pkt, err := EncodeHeartbeat(HeartbeatPing, node.BoxPub, sendTime, 42069, node.Alias)
	if err != nil {
		t.Fatalf("EncodeHeartbeat failed: %v", err)
	}

	if len(pkt) != PacketSize {
		t.Fatalf("Expected packet size %d, got %d", PacketSize, len(pkt))
	}

	parsed, err := ParseHeartbeat(pkt)
	if err != nil {
		t.Fatalf("ParseHeartbeat failed: %v", err)
	}

	if parsed.Subtype != HeartbeatPing {
		t.Fatalf("Expected subtype HeartbeatPing, got %d", parsed.Subtype)
	}
	if !bytes.Equal(parsed.SenderPub[:], node.BoxPub[:]) {
		t.Fatalf("Sender pubkey mismatch")
	}
	if parsed.Timestamp != sendTime {
		t.Fatalf("Expected timestamp %d, got %d", sendTime, parsed.Timestamp)
	}
	if parsed.Port != 42069 {
		t.Fatalf("Expected port 42069, got %d", parsed.Port)
	}
	if parsed.Alias != "HeartbeatNode" {
		t.Fatalf("Expected alias 'HeartbeatNode', got '%s'", parsed.Alias)
	}

	// Test Pong roundtrip with latency calculation
	pongTime := time.Now().UnixNano()
	pongPkt, err := EncodeHeartbeat(HeartbeatPong, node.BoxPub, sendTime, 42069, node.Alias)
	if err != nil {
		t.Fatalf("EncodeHeartbeat pong failed: %v", err)
	}

	parsedPong, err := ParseHeartbeat(pongPkt)
	if err != nil {
		t.Fatalf("ParseHeartbeat pong failed: %v", err)
	}
	if parsedPong.Subtype != HeartbeatPong {
		t.Fatalf("Expected HeartbeatPong")
	}

	rtt := time.Since(time.Unix(0, parsedPong.Timestamp))
	if rtt < 0 {
		t.Fatalf("RTT cannot be negative")
	}
	_ = pongTime
}

func TestDHTQueryResponseEncodeDecode(t *testing.T) {
	nodeA, err := identity.Generate("NodeA")
	if err != nil {
		t.Fatal(err)
	}
	nodeB, err := identity.Generate("NodeB")
	if err != nil {
		t.Fatal(err)
	}
	nodeC, err := identity.Generate("NodeC")
	if err != nil {
		t.Fatal(err)
	}

	// 1. Query
	queryPkt, err := EncodeDHTQuery(nodeA.BoxPub, 42069, nodeB.BoxPub, nodeA.Alias)
	if err != nil {
		t.Fatalf("EncodeDHTQuery failed: %v", err)
	}

	parsedQuery, err := ParseDHTQuery(queryPkt)
	if err != nil {
		t.Fatalf("ParseDHTQuery failed: %v", err)
	}
	if !bytes.Equal(parsedQuery.SenderPub[:], nodeA.BoxPub[:]) {
		t.Fatalf("SenderPub mismatch")
	}
	if !bytes.Equal(parsedQuery.TargetPub[:], nodeB.BoxPub[:]) {
		t.Fatalf("TargetPub mismatch")
	}
	if parsedQuery.Port != 42069 {
		t.Fatalf("Port mismatch: %d", parsedQuery.Port)
	}
	if parsedQuery.Alias != "NodeA" {
		t.Fatalf("Alias mismatch: %s", parsedQuery.Alias)
	}

	// 2. Response with multiple neighbors
	neighbors := []DHTNeighbor{
		{
			BoxPub: nodeB.BoxPub,
			IP:     net.ParseIP("192.168.1.100"),
			Port:   42069,
			Alias:  "NodeB-Anchor",
		},
		{
			BoxPub: nodeC.BoxPub,
			IP:     net.ParseIP("10.0.0.50"),
			Port:   42070,
			Alias:  "NodeC-Relay",
		},
	}

	respPkt, err := EncodeDHTResponse(nodeA.BoxPub, neighbors)
	if err != nil {
		t.Fatalf("EncodeDHTResponse failed: %v", err)
	}

	parsedResp, err := ParseDHTResponse(respPkt)
	if err != nil {
		t.Fatalf("ParseDHTResponse failed: %v", err)
	}

	if !bytes.Equal(parsedResp.ResponderPub[:], nodeA.BoxPub[:]) {
		t.Fatalf("ResponderPub mismatch")
	}
	if len(parsedResp.Neighbors) != 2 {
		t.Fatalf("Expected 2 neighbors, got %d", len(parsedResp.Neighbors))
	}
	if !bytes.Equal(parsedResp.Neighbors[0].BoxPub[:], nodeB.BoxPub[:]) {
		t.Fatalf("Neighbor 0 BoxPub mismatch")
	}
	if !parsedResp.Neighbors[0].IP.Equal(net.ParseIP("192.168.1.100")) {
		t.Fatalf("Neighbor 0 IP mismatch: %v", parsedResp.Neighbors[0].IP)
	}
	if parsedResp.Neighbors[0].Port != 42069 {
		t.Fatalf("Neighbor 0 Port mismatch: %d", parsedResp.Neighbors[0].Port)
	}
	if parsedResp.Neighbors[0].Alias != "NodeB-Anchor" {
		t.Fatalf("Neighbor 0 Alias mismatch: %s", parsedResp.Neighbors[0].Alias)
	}

	if !bytes.Equal(parsedResp.Neighbors[1].BoxPub[:], nodeC.BoxPub[:]) {
		t.Fatalf("Neighbor 1 BoxPub mismatch")
	}
	if !parsedResp.Neighbors[1].IP.Equal(net.ParseIP("10.0.0.50")) {
		t.Fatalf("Neighbor 1 IP mismatch: %v", parsedResp.Neighbors[1].IP)
	}
}

func TestSphinx3HopOnionRoute(t *testing.T) {
	origin, _ := identity.Generate("Origin")
	relay1, _ := identity.Generate("Relay1")
	relay2, _ := identity.Generate("Relay2")
	relay3, _ := identity.Generate("Relay3")
	dest, _ := identity.Generate("Destination")

	// 3 Intermediate Mixnet Relays + Destination (3-hop relay tunnel)
	hops := []OnionRouteHop{
		{HopPub: relay1.BoxPub},
		{HopPub: relay2.BoxPub},
		{HopPub: relay3.BoxPub},
		{HopPub: dest.BoxPub},
	}

	secretMessage := []byte("Zero-knowledge 3-hop Sphinx payload through sovereign relays!")
	packet, err := BuildOnionPacket(hops, SubtypeChat, secretMessage)
	if err != nil {
		t.Fatalf("BuildOnionPacket failed: %v", err)
	}

	// Hop 1: Relay 1
	res1, err := PeelOnionLayer(packet, relay1.BoxPriv)
	if err != nil {
		t.Fatalf("Relay1 peel failed: %v", err)
	}
	if res1.IsFinal {
		t.Fatalf("Relay1 should not be final")
	}
	if res1.NextHopHex != relay2.BoxPubHex {
		t.Fatalf("Relay1 next hop must be Relay2, got %s", res1.NextHopHex)
	}

	// Hop 2: Relay 2
	res2, err := PeelOnionLayer(res1.NextHopFrame, relay2.BoxPriv)
	if err != nil {
		t.Fatalf("Relay2 peel failed: %v", err)
	}
	if res2.IsFinal {
		t.Fatalf("Relay2 should not be final")
	}
	if res2.NextHopHex != relay3.BoxPubHex {
		t.Fatalf("Relay2 next hop must be Relay3, got %s", res2.NextHopHex)
	}

	// Hop 3: Relay 3
	res3, err := PeelOnionLayer(res2.NextHopFrame, relay3.BoxPriv)
	if err != nil {
		t.Fatalf("Relay3 peel failed: %v", err)
	}
	if res3.IsFinal {
		t.Fatalf("Relay3 should not be final")
	}
	if res3.NextHopHex != dest.BoxPubHex {
		t.Fatalf("Relay3 next hop must be Destination, got %s", res3.NextHopHex)
	}

	// Hop 4: Destination
	resDest, err := PeelOnionLayer(res3.NextHopFrame, dest.BoxPriv)
	if err != nil {
		t.Fatalf("Destination peel failed: %v", err)
	}
	if !resDest.IsFinal {
		t.Fatalf("Destination must be final")
	}
	if resDest.Subtype != SubtypeChat {
		t.Fatalf("Subtype mismatch")
	}
	if !bytes.Equal(resDest.Payload, secretMessage) {
		t.Fatalf("Decrypted payload mismatch: %s != %s", string(resDest.Payload), string(secretMessage))
	}

	_ = origin
}

func TestTopicMessageEncodeDecode(t *testing.T) {
	node, err := identity.Generate("GossipNode")
	if err != nil {
		t.Fatal(err)
	}

	topic := "general"
	now := time.Now().UnixNano()
	payload := []byte("Decentralized GossipSub broadcast payload on topic general")

	pkt, err := EncodeTopicMessage(node.SignPriv, node.BoxPub, node.Alias, topic, now, payload)
	if err != nil {
		t.Fatalf("EncodeTopicMessage failed: %v", err)
	}

	if len(pkt) != PacketSize {
		t.Fatalf("Expected packet size %d, got %d", PacketSize, len(pkt))
	}

	parsed, err := ParseTopicMessage(pkt)
	if err != nil {
		t.Fatalf("ParseTopicMessage failed: %v", err)
	}

	if parsed.Topic != topic {
		t.Fatalf("Expected topic %s, got %s", topic, parsed.Topic)
	}
	if parsed.Timestamp != now {
		t.Fatalf("Expected timestamp %d, got %d", now, parsed.Timestamp)
	}
	if parsed.Alias != node.Alias {
		t.Fatalf("Expected alias %s, got %s", node.Alias, parsed.Alias)
	}
	if !bytes.Equal(parsed.BoxPub[:], node.BoxPub[:]) {
		t.Fatalf("BoxPub mismatch")
	}
	if !bytes.Equal(parsed.SignPub[:], node.SignPub) {
		t.Fatalf("SignPub mismatch")
	}
	if !bytes.Equal(parsed.Payload, payload) {
		t.Fatalf("Payload mismatch: %s != %s", string(parsed.Payload), string(payload))
	}

	// Test Tamper rejection (modify 1 byte in the payload area)
	// In the frame, offset 207 + len(topic) + 2 is start of payload
	tamperedPkt := pkt
	tamperedPkt[220] ^= 0xFF
	_, err = ParseTopicMessage(tamperedPkt)
	if err == nil {
		t.Fatalf("ParseTopicMessage should have rejected tampered payload with invalid Ed25519 signature")
	}
}

func TestOnionHeaderAndPayloadUseDistinctSubkeys(t *testing.T) {
	var secret [32]byte
	for i := range secret {
		secret[i] = byte(i + 1)
	}
	hdrKey := deriveOnionSubkey("ZOTH_ONION_HDR_V1:", secret)
	payKey := deriveOnionSubkey("ZOTH_ONION_PAY_V1:", secret)
	if bytes.Equal(hdrKey[:], payKey[:]) {
		t.Fatalf("header and payload subkeys must be distinct to prevent ChaCha20-Poly1305 nonce reuse")
	}
	if bytes.Equal(hdrKey[:], secret[:]) || bytes.Equal(payKey[:], secret[:]) {
		t.Fatalf("derived subkeys must not equal raw ECDH shared secret")
	}

	dest, err := identity.Generate("TamperDest")
	if err != nil {
		t.Fatal(err)
	}
	pkt, err := BuildOnionPacket([]OnionRouteHop{{HopPub: dest.BoxPub}}, SubtypeChat, []byte("domain-separated-aead"))
	if err != nil {
		t.Fatalf("BuildOnionPacket failed: %v", err)
	}
	// Corrupting payload ciphertext must fail AEAD verification
	tampered := pkt
	tampered[110] ^= 0xFF
	if _, err := PeelOnionLayer(tampered, dest.BoxPriv); err == nil {
		t.Fatalf("expected PeelOnionLayer to reject tampered payload")
	}
}

func TestSignedBeacon_VerifyAndRejectTamperAndUnsigned(t *testing.T) {
	node, err := identity.Generate("SignedBeaconNode")
	if err != nil {
		t.Fatal(err)
	}
	var nonce [16]byte
	copy(nonce[:], []byte("0123456789abcdef"))
	now := time.Now().Unix()

	pkt, err := EncodeSignedBeacon(node.SignPriv, node.BoxPub, 42069, node.Alias, now, nonce)
	if err != nil {
		t.Fatalf("EncodeSignedBeacon failed: %v", err)
	}
	parsed, err := ParseSignedBeacon(pkt)
	if err != nil {
		t.Fatalf("ParseSignedBeacon failed: %v", err)
	}
	if parsed.Alias != node.Alias || parsed.ListenPort != 42069 || parsed.Timestamp != now {
		t.Fatalf("parsed signed beacon fields mismatch: %+v", parsed)
	}
	if !bytes.Equal(parsed.BoxPub[:], node.BoxPub[:]) || !bytes.Equal(parsed.SignPub[:], node.SignPub) {
		t.Fatalf("parsed signed beacon keys mismatch")
	}

	// Tamper with alias byte -> must fail Ed25519 signature verification
	tamperedAlias := pkt
	tamperedAlias[40] ^= 0x55
	if _, err := ParseSignedBeacon(tamperedAlias); err == nil {
		t.Fatalf("expected tampered beacon alias to be rejected")
	}

	// Tamper with signature byte -> must fail
	tamperedSig := pkt
	tamperedSig[150] ^= 0xFF
	if _, err := ParseSignedBeacon(tamperedSig); err == nil {
		t.Fatalf("expected tampered beacon signature to be rejected")
	}

	// Legacy unsigned beacon must be rejected by ParseSignedBeacon
	unsignedPkt, err := EncodeBeacon(node.BoxPub, 42069, node.Alias)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseSignedBeacon(unsignedPkt); err == nil {
		t.Fatalf("expected unsigned legacy beacon to be rejected")
	}
}

func TestForwardSecretHandshake_InitRespKeyAgreementAndTamperRejection(t *testing.T) {
	alice, err := identity.Generate("Alice-FS")
	if err != nil {
		t.Fatal(err)
	}
	bob, err := identity.Generate("Bob-FS")
	if err != nil {
		t.Fatal(err)
	}

	aliceEphemPub, aliceEphemPriv, err := crypto.GenerateEphemeralKeypair()
	if err != nil {
		t.Fatal(err)
	}
	bobEphemPub, bobEphemPriv, err := crypto.GenerateEphemeralKeypair()
	if err != nil {
		t.Fatal(err)
	}

	var initNonce, respNonce [16]byte
	copy(initNonce[:], []byte("init-nonce-12345"))
	copy(respNonce[:], []byte("resp-nonce-67890"))

	initPkt, err := EncodeHandshakeInit(alice.SignPriv, alice.BoxPub, aliceEphemPub, 42069, alice.Alias, time.Now().Unix(), initNonce)
	if err != nil {
		t.Fatalf("EncodeHandshakeInit failed: %v", err)
	}
	parsedInit, err := ParseHandshake(initPkt)
	if err != nil {
		t.Fatalf("ParseHandshake(init) failed: %v", err)
	}

	// Tamper with ephemeral pubkey inside HandshakeInit -> must fail Ed25519 verification
	tamperedInit := initPkt
	tamperedInit[75] ^= 0xAA
	if _, err := ParseHandshake(tamperedInit); err == nil {
		t.Fatalf("expected tampered HandshakeInit ephemeral key to be rejected")
	}

	respPkt, err := EncodeHandshakeResp(bob.SignPriv, bob.BoxPub, bobEphemPub, 42070, bob.Alias, time.Now().Unix(), respNonce, parsedInit.Nonce)
	if err != nil {
		t.Fatalf("EncodeHandshakeResp failed: %v", err)
	}
	parsedResp, err := ParseHandshake(respPkt)
	if err != nil {
		t.Fatalf("ParseHandshake(resp) failed: %v", err)
	}
	if !bytes.Equal(parsedResp.EchoNonce[:], initNonce[:]) {
		t.Fatalf("HandshakeResp did not echo initiator nonce")
	}

	aliceKey, err := crypto.DeriveEphemeralHandshakeKey(aliceEphemPriv, parsedResp.EphemeralPub, alice.BoxPriv, bob.BoxPub, alice.BoxPub, initNonce, parsedResp.Nonce)
	if err != nil {
		t.Fatal(err)
	}
	bobKey, err := crypto.DeriveEphemeralHandshakeKey(bobEphemPriv, parsedInit.EphemeralPub, bob.BoxPriv, alice.BoxPub, bob.BoxPub, parsedInit.Nonce, respNonce)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(aliceKey[:], bobKey[:]) {
		t.Fatalf("Alice and Bob derived different forward-secret session keys")
	}
}
