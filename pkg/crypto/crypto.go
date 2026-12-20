package crypto

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"

	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/curve25519"
	"golang.org/x/crypto/hkdf"
)

// GenerateEphemeralKeypair generates a random ephemeral X25519 scalar & public point.
func GenerateEphemeralKeypair() (pub [32]byte, priv [32]byte, err error) {
	if _, err = io.ReadFull(rand.Reader, priv[:]); err != nil {
		return pub, priv, fmt.Errorf("failed to generate random bytes: %w", err)
	}
	// RFC 7748 clamping
	priv[0] &= 248
	priv[31] &= 127
	priv[31] |= 64

	curve25519.ScalarBaseMult(&pub, &priv)
	return pub, priv, nil
}

// ComputeSharedSecret derives an X25519 shared secret between our private key and peer's public key.
func ComputeSharedSecret(ourPriv [32]byte, peerPub [32]byte) ([32]byte, error) {
	shared, err := curve25519.X25519(ourPriv[:], peerPub[:])
	if err != nil {
		return [32]byte{}, fmt.Errorf("ecdh failed: %w", err)
	}
	var res [32]byte
	copy(res[:], shared)
	return res, nil
}

// DeriveSessionKeys uses HKDF-SHA256 to derive bidirectional transmission keys from a shared secret.
// initiator: true if this node initiated the handshake, false if responder.
func DeriveSessionKeys(sharedSecret [32]byte, salt []byte, info []byte, initiator bool) (txKey [32]byte, rxKey [32]byte, err error) {
	hk := hkdf.New(sha256.New, sharedSecret[:], salt, info)
	var keyMaterial [64]byte
	if _, err := io.ReadFull(hk, keyMaterial[:]); err != nil {
		return txKey, rxKey, fmt.Errorf("hkdf extraction failed: %w", err)
	}

	if initiator {
		copy(txKey[:], keyMaterial[0:32])
		copy(rxKey[:], keyMaterial[32:64])
	} else {
		copy(rxKey[:], keyMaterial[0:32])
		copy(txKey[:], keyMaterial[32:64])
	}
	return txKey, rxKey, nil
}

// EncryptChaCha encrypts plaintext using ChaCha20-Poly1305 AEAD with a 12-byte nonce.
func EncryptChaCha(key [32]byte, nonce []byte, plaintext []byte, aad []byte) ([]byte, error) {
	aead, err := chacha20poly1305.New(key[:])
	if err != nil {
		return nil, fmt.Errorf("chacha cipher init failed: %w", err)
	}
	if len(nonce) != aead.NonceSize() {
		return nil, fmt.Errorf("invalid nonce length: got %d, expected %d", len(nonce), aead.NonceSize())
	}
	return aead.Seal(nil, nonce, plaintext, aad), nil
}

// DecryptChaCha decrypts ciphertext using ChaCha20-Poly1305 AEAD.
func DecryptChaCha(key [32]byte, nonce []byte, ciphertext []byte, aad []byte) ([]byte, error) {
	aead, err := chacha20poly1305.New(key[:])
	if err != nil {
		return nil, fmt.Errorf("chacha cipher init failed: %w", err)
	}
	if len(nonce) != aead.NonceSize() {
		return nil, fmt.Errorf("invalid nonce length: got %d, expected %d", len(nonce), aead.NonceSize())
	}
	return aead.Open(nil, nonce, ciphertext, aad)
}

// GenerateRandomBytes returns n cryptographically secure random bytes.
func GenerateRandomBytes(n int) ([]byte, error) {
	b := make([]byte, n)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return nil, err
	}
	return b, nil
}

// DerivePairwiseAEADKey performs X25519 ECDH between ourPriv and peerPub and
// derives a domain-separated 32-byte ChaCha20-Poly1305 AEAD key via HKDF-SHA256.
// Both peers derive the exact same key regardless of who initiates because the
// static public keys are canonically ordered in the HKDF info transcript.
func DerivePairwiseAEADKey(ourPriv [32]byte, peerPub [32]byte, ourPub [32]byte) ([32]byte, error) {
	shared, err := ComputeSharedSecret(ourPriv, peerPub)
	if err != nil {
		return [32]byte{}, err
	}
	var low, high [32]byte
	if bytes.Compare(ourPub[:], peerPub[:]) <= 0 {
		low, high = ourPub, peerPub
	} else {
		low, high = peerPub, ourPub
	}
	info := make([]byte, 0, len("ZOTH_DIRECT_AEAD_V2:")+64)
	info = append(info, []byte("ZOTH_DIRECT_AEAD_V2:")...)
	info = append(info, low[:]...)
	info = append(info, high[:]...)

	hk := hkdf.New(sha256.New, shared[:], []byte("zothnet-pairwise-v2"), info)
	var out [32]byte
	if _, err := io.ReadFull(hk, out[:]); err != nil {
		return [32]byte{}, fmt.Errorf("pairwise hkdf failed: %w", err)
	}
	return out, nil
}

// DeriveEphemeralHandshakeKey combines forward-secret ephemeral X25519 ECDH (ee)
// with static-identity X25519 ECDH (ss) via HKDF-SHA256 bound to both nonces and
// static public keys, yielding a 32-byte forward-secret ChaCha20-Poly1305 AEAD key.
func DeriveEphemeralHandshakeKey(
	ourEphemPriv [32]byte, peerEphemPub [32]byte,
	ourStaticPriv [32]byte, peerStaticPub [32]byte,
	ourStaticPub [32]byte,
	initNonce [16]byte, respNonce [16]byte,
) ([32]byte, error) {
	ee, err := ComputeSharedSecret(ourEphemPriv, peerEphemPub)
	if err != nil {
		return [32]byte{}, fmt.Errorf("ephemeral ecdh failed: %w", err)
	}
	ss, err := ComputeSharedSecret(ourStaticPriv, peerStaticPub)
	if err != nil {
		return [32]byte{}, fmt.Errorf("static ecdh failed: %w", err)
	}

	ikm := make([]byte, 64)
	copy(ikm[0:32], ee[:])
	copy(ikm[32:64], ss[:])

	salt := make([]byte, 32)
	copy(salt[0:16], initNonce[:])
	copy(salt[16:32], respNonce[:])

	var lowPub, highPub [32]byte
	if bytes.Compare(ourStaticPub[:], peerStaticPub[:]) <= 0 {
		lowPub, highPub = ourStaticPub, peerStaticPub
	} else {
		lowPub, highPub = peerStaticPub, ourStaticPub
	}

	info := make([]byte, 0, len("ZOTH_FS_SESSION_V2:")+64)
	info = append(info, []byte("ZOTH_FS_SESSION_V2:")...)
	info = append(info, lowPub[:]...)
	info = append(info, highPub[:]...)

	hk := hkdf.New(sha256.New, ikm, salt, info)
	var sessionKey [32]byte
	if _, err := io.ReadFull(hk, sessionKey[:]); err != nil {
		return [32]byte{}, fmt.Errorf("handshake hkdf failed: %w", err)
	}
	return sessionKey, nil
}

// DefaultNearbyRoomPassphrase is the built-in zero-config mesh key for the local
// nearby Wi-Fi/P2P encrypted group room so nearby ZothNet devices can chat immediately
// off-grid without 1-by-1 pairing first. Users may supply a custom passphrase for
// private local group rooms.
const DefaultNearbyRoomPassphrase = "zothnet-nearby-mesh-v1"

// DeriveRoomKey derives a 32-byte ChaCha20-Poly1305 AEAD key and an 8-byte RoomTag
// from a canonicalized room name and shared room passphrase via HKDF-SHA256.
func DeriveRoomKey(roomName string, passphrase string) (key [32]byte, tag [8]byte, err error) {
	rn := string(bytes.ToLower(bytes.TrimSpace([]byte(roomName))))
	if rn == "" {
		rn = "nearby"
	}
	pass := string(bytes.TrimSpace([]byte(passphrase)))
	if pass == "" {
		pass = DefaultNearbyRoomPassphrase
	}
	salt := append([]byte("zothnet-room-aead-v1:"), []byte(rn)...)
	hk := hkdf.New(sha256.New, []byte(pass), salt, []byte("ChaCha20-Poly1305-Room-Key-V1"))
	if _, err := io.ReadFull(hk, key[:]); err != nil {
		return key, tag, fmt.Errorf("room hkdf failed: %w", err)
	}
	h := sha256.New()
	h.Write([]byte("ZOTH_ROOM_TAG_V1:"))
	h.Write(key[:])
	sum := h.Sum(nil)
	copy(tag[:], sum[:8])
	return key, tag, nil
}
