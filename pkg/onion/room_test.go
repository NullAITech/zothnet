package onion

import (
	"crypto/ed25519"
	"crypto/rand"
	"testing"
	"time"

	"github.com/1nc0gn30/zothnet/pkg/crypto"
)

func TestRoomBroadcastAEADAndEd25519(t *testing.T) {
	signPub, signPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	boxPub, _, err := crypto.GenerateEphemeralKeypair()
	if err != nil {
		t.Fatal(err)
	}
	roomKey, roomTag, err := crypto.DeriveRoomKey("nearby", "")
	if err != nil {
		t.Fatal(err)
	}

	tsMs := time.Now().UnixMilli()
	pkt, msgID, err := EncodeRoomBroadcast(signPriv, boxPub, roomKey, roomTag, "Echo-77", "nearby", "Storm shelter open at Pier 4", tsMs, [16]byte{})
	if err != nil {
		t.Fatalf("EncodeRoomBroadcast failed: %v", err)
	}
	if len(pkt) != PacketSize {
		t.Fatalf("expected constant %dB frame, got %d", PacketSize, len(pkt))
	}

	decoded, err := DecodeRoomBroadcast(pkt, roomKey, roomTag)
	if err != nil {
		t.Fatalf("DecodeRoomBroadcast failed: %v", err)
	}
	if decoded.MsgID != msgID || decoded.Body != "Storm shelter open at Pier 4" || decoded.Alias != "Echo-77" || decoded.Room != "nearby" {
		t.Fatalf("unexpected decoded room payload: %+v", decoded)
	}
	if string(decoded.SignPub[:]) != string(signPub) {
		t.Fatal("decoded SignPub mismatch")
	}

	// Wrong room passphrase must fail
	wrongKey, wrongTag, _ := crypto.DeriveRoomKey("nearby", "wrong-secret")
	if _, err := DecodeRoomBroadcast(pkt, wrongKey, wrongTag); err == nil {
		t.Fatal("expected wrong room key to reject frame")
	}

	// 1-bit ciphertext tamper must fail ChaCha20-Poly1305 AEAD
	tampered := pkt
	tampered[40] ^= 0x01
	if _, err := DecodeRoomBroadcast(tampered, roomKey, roomTag); err == nil {
		t.Fatal("expected 1-bit ciphertext flip to fail Poly1305 AEAD")
	}

	// 1-bit nonce/AAD tamper must fail ChaCha20-Poly1305 AEAD
	aadTampered := pkt
	aadTampered[14] ^= 0x80
	if _, err := DecodeRoomBroadcast(aadTampered, roomKey, roomTag); err == nil {
		t.Fatal("expected nonce/AAD tamper to fail Poly1305 AEAD")
	}
}
