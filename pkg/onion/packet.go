package onion

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/1nc0gn30/zothnet/pkg/crypto"
)

// PacketSize is fixed to exactly 1280 bytes (IPv6 minimum MTU).
// This guarantees zero packet fragmentation and zero packet-length metadata leakage.
const PacketSize = 1280

// Packet types
const (
	TypeBeacon        byte = 0x01 // Local broadcast discovery
	TypeHandshakeInit byte = 0x02 // Ephemeral handshake initiation
	TypeHandshakeResp byte = 0x03 // Ephemeral handshake response
	TypeDirectData    byte = 0x04 // 1-hop encrypted payload
	TypeOnionRoute    byte = 0x05 // Multi-hop onion routed frame
	TypeHeartbeat     byte = 0x06 // Mesh keep-alive ping/pong
	TypeDHTQuery      byte = 0x07 // Distributed DHT peer discovery query (FindNode)
	TypeDHTResponse   byte = 0x08 // Distributed DHT peer discovery response (Neighbors)
	TypeTopicMessage  byte = 0x09 // Topic-Based GossipSub channel message
	TypeRoomBroadcast byte = 0x0A // AEAD-encrypted + Ed25519-signed Nearby Room broadcast
	TypeFileChunk     byte = 0x0B // AEAD-encrypted + Ed25519-signed P2P / Room chunked file drop
)

// File drop scopes and chunk kinds for TypeFileChunk (0x0B)
const (
	FileScopeDM   byte = 0x01 // Direct pairwise / ephemeral X25519 encrypted file drop
	FileScopeRoom byte = 0x02 // Nearby Encrypted Mesh Room (DeriveRoomKey) file drop

	FileChunkMeta byte = 0x01 // Signed file metadata & SHA-256 manifest frame
	FileChunkData byte = 0x02 // Signed file data slice frame

	MaxFileDropBytes    = 4 * 1024 * 1024 // 4 MiB maximum P2P/Room encrypted file drop
	MaxFileChunkPayload = 1024            // 1 KiB payload per 1,280B constant-MTU frame
	MaxFileDropChunks   = MaxFileDropBytes / MaxFileChunkPayload
)

// Heartbeat subtypes
const (
	HeartbeatPing byte = 0x01 // NAT keepalive ping
	HeartbeatPong byte = 0x02 // NAT keepalive pong
)

// Sub-types for DirectData and Onion payloads
const (
	SubtypeChat byte = 0x10 // Encrypted text message
	SubtypePing byte = 0x11 // Ping latency check
	SubtypePong byte = 0x12 // Pong response
	SubtypeFile byte = 0x13 // P2P File stream chunk
	SubtypeMesh byte = 0x14 // Routing / Peer announcement
)

// Magic header prefix for ZothNet packets: 0x5A, 0x4F, 0x54, 0x48 ('Z', 'O', 'T', 'H')
var MagicBytes = [4]byte{'Z', 'O', 'T', 'H'}

// RawPacket represents a fixed-size 1280-byte wire frame.
type RawPacket [PacketSize]byte

// PadPacket pads any buffer with cryptographically secure random bytes to exactly PacketSize.
func PadPacket(data []byte) (RawPacket, error) {
	var packet RawPacket
	if len(data) > PacketSize {
		return packet, fmt.Errorf("data exceeds maximum packet size (%d > %d)", len(data), PacketSize)
	}

	copy(packet[:], data)
	// Pad the rest with random noise to prevent traffic pattern analysis
	if len(data) < PacketSize {
		if _, err := io.ReadFull(rand.Reader, packet[len(data):]); err != nil {
			return packet, err
		}
	}
	return packet, nil
}

// BeaconPayload represents the unencrypted broadcast discovery beacon payload.
type BeaconPayload struct {
	Magic     [4]byte
	Type      byte
	NodeID    [32]byte // X25519 BoxPub
	ListenPort uint16
	Alias     [32]byte
	Timestamp int64
}

// BeaconSigMagic marks v2 Ed25519-signed discovery beacons inside TypeBeacon frames.
var BeaconSigMagic = [4]byte{'S', 'I', 'G', '2'}

// SignedBeacon represents a cryptographically verified v2 discovery beacon.
type SignedBeacon struct {
	BoxPub     [32]byte // Static X25519 encryption public key
	SignPub    [32]byte // Static Ed25519 signing public key
	ListenPort uint16   // Sender UDP mesh port
	Alias      string   // Stealth pseudonym
	Timestamp  int64    // Unix timestamp (seconds)
	Nonce      [16]byte // 128-bit CSPRNG replay-protection nonce
	Signature  [64]byte // Ed25519 signature over canonical preimage
}

// ComputeBeaconSignData builds the canonical preimage for v2 signed discovery beacons.
func ComputeBeaconSignData(boxPub [32]byte, signPub [32]byte, listenPort uint16, alias string, timestamp int64, nonce [16]byte) []byte {
	var aliasBytes [32]byte
	copy(aliasBytes[:], []byte(alias))

	buf := make([]byte, 0, len("ZOTH_BEACON_V2:")+32+32+2+32+8+16)
	buf = append(buf, []byte("ZOTH_BEACON_V2:")...)
	buf = append(buf, boxPub[:]...)
	buf = append(buf, signPub[:]...)

	var portBytes [2]byte
	binary.BigEndian.PutUint16(portBytes[:], listenPort)
	buf = append(buf, portBytes[:]...)
	buf = append(buf, aliasBytes[:]...)

	var timeBytes [8]byte
	binary.BigEndian.PutUint64(timeBytes[:], uint64(timestamp))
	buf = append(buf, timeBytes[:]...)
	buf = append(buf, nonce[:]...)
	return buf
}

// EncodeSignedBeacon serializes a 1280-byte Ed25519-signed discovery beacon with timestamp and nonce.
// Layout:
// [0:4]   Magic ('ZOTH')
// [4]     TypeBeacon (0x01)
// [5:37]  BoxPub (32B X25519)
// [37:39] ListenPort (uint16)
// [39:71] Alias (32B null-padded)
// [71:79] Timestamp (int64 unix seconds)
// [79:95] Nonce (16B CSPRNG)
// [95:99] BeaconSigMagic ('SIG2')
// [99:131] SignPub (32B Ed25519)
// [131:195] Signature (64B Ed25519)
// [195:1280] Random padding
func EncodeSignedBeacon(signPriv ed25519.PrivateKey, boxPub [32]byte, listenPort uint16, alias string, timestamp int64, nonce [16]byte) (RawPacket, error) {
	if len(signPriv) != ed25519.PrivateKeySize {
		return RawPacket{}, errors.New("invalid ed25519 private key size")
	}
	if timestamp == 0 {
		timestamp = time.Now().Unix()
	}
	allZeroNonce := true
	for _, b := range nonce {
		if b != 0 {
			allZeroNonce = false
			break
		}
	}
	if allZeroNonce {
		if _, err := io.ReadFull(rand.Reader, nonce[:]); err != nil {
			return RawPacket{}, fmt.Errorf("failed to generate beacon nonce: %w", err)
		}
	}

	signPub := signPriv.Public().(ed25519.PublicKey)
	var signPub32 [32]byte
	copy(signPub32[:], signPub)

	var aliasBytes [32]byte
	copy(aliasBytes[:], []byte(alias))
	trimmedAlias := string(bytes.TrimRight(aliasBytes[:], "\x00"))

	preimage := ComputeBeaconSignData(boxPub, signPub32, listenPort, trimmedAlias, timestamp, nonce)
	sig := ed25519.Sign(signPriv, preimage)

	buf := new(bytes.Buffer)
	buf.Write(MagicBytes[:])
	buf.WriteByte(TypeBeacon)
	buf.Write(boxPub[:])

	var portBytes [2]byte
	binary.BigEndian.PutUint16(portBytes[:], listenPort)
	buf.Write(portBytes[:])
	buf.Write(aliasBytes[:])

	var timeBytes [8]byte
	binary.BigEndian.PutUint64(timeBytes[:], uint64(timestamp))
	buf.Write(timeBytes[:])
	buf.Write(nonce[:])
	buf.Write(BeaconSigMagic[:])
	buf.Write(signPub32[:])
	buf.Write(sig)

	return PadPacket(buf.Bytes())
}

// ParseSignedBeacon decodes and strictly verifies an Ed25519-signed v2 discovery beacon.
func ParseSignedBeacon(p RawPacket) (*SignedBeacon, error) {
	if !bytes.Equal(p[0:4], MagicBytes[:]) {
		return nil, errors.New("invalid magic bytes")
	}
	if p[4] != TypeBeacon {
		return nil, errors.New("not a beacon packet")
	}
	if !bytes.Equal(p[95:99], BeaconSigMagic[:]) {
		return nil, errors.New("unsigned legacy beacon rejected (missing SIG2 marker)")
	}

	b := &SignedBeacon{
		ListenPort: binary.BigEndian.Uint16(p[37:39]),
		Alias:      string(bytes.TrimRight(p[39:71], "\x00")),
		Timestamp:  int64(binary.BigEndian.Uint64(p[71:79])),
	}
	copy(b.BoxPub[:], p[5:37])
	copy(b.Nonce[:], p[79:95])
	copy(b.SignPub[:], p[99:131])
	copy(b.Signature[:], p[131:195])

	preimage := ComputeBeaconSignData(b.BoxPub, b.SignPub, b.ListenPort, b.Alias, b.Timestamp, b.Nonce)
	if !ed25519.Verify(b.SignPub[:], preimage, b.Signature[:]) {
		return nil, errors.New("invalid ed25519 signature on discovery beacon")
	}
	return b, nil
}

// EncodeBeacon serializes a local discovery beacon with real Unix timestamp.
// New nodes should emit EncodeSignedBeacon; EncodeBeacon is preserved for
// transport-wrapping tests and backwards compatibility.
func EncodeBeacon(boxPub [32]byte, listenPort uint16, alias string) (RawPacket, error) {
	buf := new(bytes.Buffer)
	buf.Write(MagicBytes[:])
	buf.WriteByte(TypeBeacon)
	buf.Write(boxPub[:])

	portBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(portBytes, listenPort)
	buf.Write(portBytes)

	var aliasBytes [32]byte
	copy(aliasBytes[:], []byte(alias))
	buf.Write(aliasBytes[:])

	timeBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(timeBytes, uint64(time.Now().Unix()))
	buf.Write(timeBytes)

	return PadPacket(buf.Bytes())
}

// ParseBeacon extracts beacon info from a raw packet.
func ParseBeacon(p RawPacket) (pub [32]byte, port uint16, alias string, err error) {
	if !bytes.Equal(p[0:4], MagicBytes[:]) {
		return pub, port, alias, errors.New("invalid magic bytes")
	}
	if p[4] != TypeBeacon {
		return pub, port, alias, errors.New("not a beacon packet")
	}
	copy(pub[:], p[5:37])
	port = binary.BigEndian.Uint16(p[37:39])

	aliasRaw := bytes.TrimRight(p[39:71], "\x00")
	alias = string(aliasRaw)
	return pub, port, alias, nil
}

// HandshakePayload represents an authenticated forward-secret ephemeral X25519 handshake frame
// (used for both TypeHandshakeInit and TypeHandshakeResp).
type HandshakePayload struct {
	PacketType   byte     // TypeHandshakeInit (0x02) or TypeHandshakeResp (0x03)
	BoxPub       [32]byte // Static X25519 public key
	SignPub      [32]byte // Static Ed25519 public key
	EphemeralPub [32]byte // Ephemeral X25519 public key (forward secrecy)
	Timestamp    int64    // Unix timestamp in seconds
	Nonce        [16]byte // 128-bit CSPRNG nonce
	EchoNonce    [16]byte // Initiator's nonce echoed in TypeHandshakeResp
	Port         uint16   // Sender UDP port
	Alias        string   // Stealth alias
	Signature    [64]byte // Ed25519 signature over canonical handshake transcript
}

func computeHandshakeSignData(packetType byte, boxPub, signPub, ephemPub [32]byte, timestamp int64, nonce, echoNonce [16]byte, port uint16, alias string) []byte {
	var aliasBytes [32]byte
	copy(aliasBytes[:], []byte(alias))
	domain := "ZOTH_HS_INIT_V1:"
	if packetType == TypeHandshakeResp {
		domain = "ZOTH_HS_RESP_V1:"
	}
	buf := make([]byte, 0, len(domain)+32*3+8+16*2+2+32)
	buf = append(buf, []byte(domain)...)
	buf = append(buf, boxPub[:]...)
	buf = append(buf, signPub[:]...)
	buf = append(buf, ephemPub[:]...)
	var tsBytes [8]byte
	binary.BigEndian.PutUint64(tsBytes[:], uint64(timestamp))
	buf = append(buf, tsBytes[:]...)
	buf = append(buf, nonce[:]...)
	if packetType == TypeHandshakeResp {
		buf = append(buf, echoNonce[:]...)
	}
	var portBytes [2]byte
	binary.BigEndian.PutUint16(portBytes[:], port)
	buf = append(buf, portBytes[:]...)
	buf = append(buf, aliasBytes[:]...)
	return buf
}

// EncodeHandshakeInit encodes an Ed25519-signed ephemeral X25519 handshake initiation frame.
func EncodeHandshakeInit(signPriv ed25519.PrivateKey, boxPub [32]byte, ephemPub [32]byte, port uint16, alias string, timestamp int64, nonce [16]byte) (RawPacket, error) {
	return encodeHandshakeFrame(TypeHandshakeInit, signPriv, boxPub, ephemPub, port, alias, timestamp, nonce, [16]byte{})
}

// EncodeHandshakeResp encodes an Ed25519-signed ephemeral X25519 handshake response frame echoing initNonce.
func EncodeHandshakeResp(signPriv ed25519.PrivateKey, boxPub [32]byte, ephemPub [32]byte, port uint16, alias string, timestamp int64, nonce [16]byte, echoNonce [16]byte) (RawPacket, error) {
	return encodeHandshakeFrame(TypeHandshakeResp, signPriv, boxPub, ephemPub, port, alias, timestamp, nonce, echoNonce)
}

func encodeHandshakeFrame(pktType byte, signPriv ed25519.PrivateKey, boxPub, ephemPub [32]byte, port uint16, alias string, timestamp int64, nonce, echoNonce [16]byte) (RawPacket, error) {
	if len(signPriv) != ed25519.PrivateKeySize {
		return RawPacket{}, errors.New("invalid ed25519 private key size")
	}
	if timestamp == 0 {
		timestamp = time.Now().Unix()
	}
	zeroNonce := true
	for _, b := range nonce {
		if b != 0 {
			zeroNonce = false
			break
		}
	}
	if zeroNonce {
		if _, err := io.ReadFull(rand.Reader, nonce[:]); err != nil {
			return RawPacket{}, err
		}
	}
	signPub := signPriv.Public().(ed25519.PublicKey)
	var signPub32 [32]byte
	copy(signPub32[:], signPub)

	var aliasBytes [32]byte
	copy(aliasBytes[:], []byte(alias))
	trimmedAlias := string(bytes.TrimRight(aliasBytes[:], "\x00"))

	preimage := computeHandshakeSignData(pktType, boxPub, signPub32, ephemPub, timestamp, nonce, echoNonce, port, trimmedAlias)
	sig := ed25519.Sign(signPriv, preimage)

	buf := new(bytes.Buffer)
	buf.Write(MagicBytes[:])          // [0:4]
	buf.WriteByte(pktType)            // [4]
	buf.Write(boxPub[:])              // [5:37]
	buf.Write(signPub32[:])           // [37:69]
	buf.Write(ephemPub[:])            // [69:101]
	var tsBytes [8]byte
	binary.BigEndian.PutUint64(tsBytes[:], uint64(timestamp))
	buf.Write(tsBytes[:])             // [101:109]
	buf.Write(nonce[:])               // [109:125]
	buf.Write(echoNonce[:])           // [125:141]
	var portBytes [2]byte
	binary.BigEndian.PutUint16(portBytes[:], port)
	buf.Write(portBytes[:])           // [141:143]
	buf.Write(aliasBytes[:])          // [143:175]
	buf.Write(sig)                    // [175:239]

	return PadPacket(buf.Bytes())
}

// ParseHandshake parses and Ed25519-verifies a TypeHandshakeInit or TypeHandshakeResp frame.
func ParseHandshake(p RawPacket) (*HandshakePayload, error) {
	if !bytes.Equal(p[0:4], MagicBytes[:]) {
		return nil, errors.New("invalid magic bytes")
	}
	pktType := p[4]
	if pktType != TypeHandshakeInit && pktType != TypeHandshakeResp {
		return nil, errors.New("not a handshake packet")
	}

	hp := &HandshakePayload{
		PacketType: pktType,
		Timestamp:  int64(binary.BigEndian.Uint64(p[101:109])),
		Port:       binary.BigEndian.Uint16(p[141:143]),
		Alias:      string(bytes.TrimRight(p[143:175], "\x00")),
	}
	copy(hp.BoxPub[:], p[5:37])
	copy(hp.SignPub[:], p[37:69])
	copy(hp.EphemeralPub[:], p[69:101])
	copy(hp.Nonce[:], p[109:125])
	copy(hp.EchoNonce[:], p[125:141])
	copy(hp.Signature[:], p[175:239])

	preimage := computeHandshakeSignData(hp.PacketType, hp.BoxPub, hp.SignPub, hp.EphemeralPub, hp.Timestamp, hp.Nonce, hp.EchoNonce, hp.Port, hp.Alias)
	if !ed25519.Verify(hp.SignPub[:], preimage, hp.Signature[:]) {
		return nil, errors.New("invalid ed25519 signature on handshake frame")
	}
	return hp, nil
}

// DirectDataPayload wraps an end-to-end encrypted message between two directly connected nodes.
// Frame layout:
// [0:4]   Magic ('ZOTH')
// [4]     TypeDirectData (0x04)
// [5:37]  Sender X25519 BoxPub
// [37:49] Nonce (12 bytes)
// [49:51] Payload length (uint16)
// [51:51+len] Encrypted ciphertext (Subtype + Content + AEAD tag)
// [51+len:1280] Random padding
func EncodeDirectData(senderPub [32]byte, sessionKey [32]byte, subtype byte, content []byte) (RawPacket, error) {
	nonce, err := crypto.GenerateRandomBytes(12)
	if err != nil {
		return RawPacket{}, err
	}

	inner := append([]byte{subtype}, content...)
	ciphertext, err := crypto.EncryptChaCha(sessionKey, nonce, inner, senderPub[:])
	if err != nil {
		return RawPacket{}, fmt.Errorf("failed to encrypt direct data: %w", err)
	}

	totalLen := len(ciphertext)
	if 51+totalLen > PacketSize {
		return RawPacket{}, fmt.Errorf("payload too large (%d > %d)", totalLen, PacketSize-51)
	}

	buf := new(bytes.Buffer)
	buf.Write(MagicBytes[:])
	buf.WriteByte(TypeDirectData)
	buf.Write(senderPub[:])
	buf.Write(nonce)

	lenBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(lenBytes, uint16(totalLen))
	buf.Write(lenBytes)
	buf.Write(ciphertext)

	return PadPacket(buf.Bytes())
}

// DecodeDirectData decodes and decrypts a TypeDirectData packet.
func DecodeDirectData(p RawPacket, sessionKey [32]byte) (senderPub [32]byte, subtype byte, content []byte, err error) {
	if !bytes.Equal(p[0:4], MagicBytes[:]) {
		return senderPub, 0, nil, errors.New("invalid magic bytes")
	}
	if p[4] != TypeDirectData {
		return senderPub, 0, nil, errors.New("not a direct data packet")
	}

	copy(senderPub[:], p[5:37])
	nonce := p[37:49]
	cipherLen := binary.BigEndian.Uint16(p[49:51])

	if 51+int(cipherLen) > PacketSize {
		return senderPub, 0, nil, errors.New("corrupt payload length")
	}

	ciphertext := p[51 : 51+cipherLen]
	plaintext, err := crypto.DecryptChaCha(sessionKey, nonce, ciphertext, senderPub[:])
	if err != nil {
		return senderPub, 0, nil, fmt.Errorf("direct data decryption failed: %w", err)
	}

	if len(plaintext) < 1 {
		return senderPub, 0, nil, errors.New("empty decrypted payload")
	}

	subtype = plaintext[0]
	content = plaintext[1:]
	return senderPub, subtype, content, nil
}

// OnionRouteHop contains routing metadata for a single onion hop
type OnionRouteHop struct {
	HopPub [32]byte // Public key of intermediate or destination node
}

// BuildOnionPacket constructs a 2 or 3 hop Sphinx-like wrapped onion packet.
// For example: Origin -> Hop 1 (Relay) -> Hop 2 (Destination).
// Hop 1 only sees that the packet came from Origin and should go to Hop 2.
// Hop 2 opens the inner payload and sees the message.
func BuildOnionPacket(hops []OnionRouteHop, subtype byte, payload []byte) (RawPacket, error) {
	if len(hops) == 0 {
		return RawPacket{}, errors.New("onion route requires at least 1 hop")
	}

	// Current layered payload starts with inner plaintext: Subtype + payload
	currentPayload := append([]byte{subtype}, payload...)

	// Peel layers from inside out (destination to first relay)
	for i := len(hops) - 1; i >= 0; i-- {
		hop := hops[i]
		ephemPub, ephemPriv, err := crypto.GenerateEphemeralKeypair()
		if err != nil {
			return RawPacket{}, err
		}

		sharedSecret, err := crypto.ComputeSharedSecret(ephemPriv, hop.HopPub)
		if err != nil {
			return RawPacket{}, err
		}

		nonce, err := crypto.GenerateRandomBytes(12)
		if err != nil {
			return RawPacket{}, err
		}

		// Derive distinct domain-separated AEAD keys for header and payload
		// so the same (key, nonce) pair is never reused under ChaCha20-Poly1305.
		headerKey := deriveOnionSubkey("ZOTH_ONION_HDR_V1:", sharedSecret)
		payloadKey := deriveOnionSubkey("ZOTH_ONION_PAY_V1:", sharedSecret)

		// Routing instruction: 0x01 if final destination, 0x02 if relay to next hop
		isFinal := byte(0x02)
		var nextHopPub [32]byte
		if i == len(hops)-1 {
			isFinal = 0x01 // Final hop
		} else {
			nextHopPub = hops[i+1].HopPub
		}

		routingHeader := append([]byte{isFinal}, nextHopPub[:]...)
		encHeader, err := crypto.EncryptChaCha(headerKey, nonce, routingHeader, ephemPub[:])
		if err != nil {
			return RawPacket{}, err
		}

		encPayload, err := crypto.EncryptChaCha(payloadKey, nonce, currentPayload, ephemPub[:])
		if err != nil {
			return RawPacket{}, err
		}

		// Layer buffer
		buf := new(bytes.Buffer)
		buf.Write(MagicBytes[:])
		buf.WriteByte(TypeOnionRoute)
		buf.Write(ephemPub[:])
		buf.Write(nonce)

		hLen := make([]byte, 2)
		binary.BigEndian.PutUint16(hLen, uint16(len(encHeader)))
		buf.Write(hLen)
		buf.Write(encHeader)

		pLen := make([]byte, 2)
		binary.BigEndian.PutUint16(pLen, uint16(len(encPayload)))
		buf.Write(pLen)
		buf.Write(encPayload)

		if i == 0 {
			// Outermost layer - pad to PacketSize
			return PadPacket(buf.Bytes())
		}

		currentPayload = buf.Bytes()
	}

	return RawPacket{}, errors.New("failed to construct onion packet")
}

// OnionProcessResult represents the outcome of peeling an onion packet
type OnionProcessResult struct {
	IsFinal     bool
	NextHopHex  string
	Subtype     byte
	Payload     []byte
	NextHopFrame RawPacket
}

// PeelOnionLayer attempts to decrypt the outer layer using our private key.
func PeelOnionLayer(p RawPacket, ourBoxPriv [32]byte) (*OnionProcessResult, error) {
	if !bytes.Equal(p[0:4], MagicBytes[:]) {
		return nil, errors.New("invalid magic bytes")
	}
	if p[4] != TypeOnionRoute {
		return nil, errors.New("not an onion route packet")
	}

	var ephemPub [32]byte
	copy(ephemPub[:], p[5:37])
	nonce := p[37:49]

	headerLen := binary.BigEndian.Uint16(p[49:51])
	offset := 51
	if offset+int(headerLen)+2 > PacketSize {
		return nil, errors.New("invalid header length")
	}
	encHeader := p[offset : offset+int(headerLen)]
	offset += int(headerLen)

	payloadLen := binary.BigEndian.Uint16(p[offset : offset+2])
	offset += 2
	if offset+int(payloadLen) > PacketSize {
		return nil, errors.New("invalid payload length")
	}
	encPayload := p[offset : offset+int(payloadLen)]

	// Compute shared secret and domain-separated header/payload AEAD subkeys
	sharedSecret, err := crypto.ComputeSharedSecret(ourBoxPriv, ephemPub)
	if err != nil {
		return nil, fmt.Errorf("onion ecdh failed: %w", err)
	}
	headerKey := deriveOnionSubkey("ZOTH_ONION_HDR_V1:", sharedSecret)
	payloadKey := deriveOnionSubkey("ZOTH_ONION_PAY_V1:", sharedSecret)

	// Decrypt routing header
	decHeader, err := crypto.DecryptChaCha(headerKey, nonce, encHeader, ephemPub[:])
	if err != nil {
		return nil, fmt.Errorf("onion header decrypt failed: %w", err)
	}
	if len(decHeader) < 33 {
		return nil, errors.New("malformed routing header")
	}

	isFinalByte := decHeader[0]
	var nextHopPub [32]byte
	copy(nextHopPub[:], decHeader[1:33])

	// Decrypt payload
	decPayload, err := crypto.DecryptChaCha(payloadKey, nonce, encPayload, ephemPub[:])
	if err != nil {
		return nil, fmt.Errorf("onion payload decrypt failed: %w", err)
	}

	if isFinalByte == 0x01 {
		// We are the final destination!
		if len(decPayload) < 1 {
			return nil, errors.New("empty inner payload")
		}
		return &OnionProcessResult{
			IsFinal: true,
			Subtype: decPayload[0],
			Payload: decPayload[1:],
		}, nil
	}

	// We are an intermediate relay hop!
	// NextHopFrame must be padded back to PacketSize
	nextFrame, err := PadPacket(decPayload)
	if err != nil {
		return nil, fmt.Errorf("failed to re-pad forwarded onion frame: %w", err)
	}

	return &OnionProcessResult{
		IsFinal:      false,
		NextHopHex:   hex.EncodeToString(nextHopPub[:]),
		NextHopFrame: nextFrame,
	}, nil
}

// deriveOnionSubkey derives an independent 32-byte ChaCha20-Poly1305 subkey
// with explicit domain separation so header and payload never reuse (key, nonce).
func deriveOnionSubkey(domain string, sharedSecret [32]byte) [32]byte {
	h := sha256.New()
	h.Write([]byte(domain))
	h.Write(sharedSecret[:])
	var out [32]byte
	copy(out[:], h.Sum(nil))
	return out
}

// HeartbeatPayload represents a keepalive/heartbeat ping or pong
type HeartbeatPayload struct {
	Subtype   byte     // HeartbeatPing (0x01) or HeartbeatPong (0x02)
	SenderPub [32]byte // Sender X25519 BoxPub
	Timestamp int64    // Unix timestamp in nanoseconds for RTT measurement
	Port      uint16   // Sender UDP listen port
	Alias     string   // Human-readable node nickname
}

// EncodeHeartbeat constructs a 1280-byte heartbeat packet
func EncodeHeartbeat(subtype byte, senderPub [32]byte, timestamp int64, port uint16, alias string) (RawPacket, error) {
	buf := new(bytes.Buffer)
	buf.Write(MagicBytes[:])
	buf.WriteByte(TypeHeartbeat)
	buf.WriteByte(subtype)
	buf.Write(senderPub[:])

	timeBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(timeBytes, uint64(timestamp))
	buf.Write(timeBytes)

	portBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(portBytes, port)
	buf.Write(portBytes)

	var aliasBytes [32]byte
	copy(aliasBytes[:], []byte(alias))
	buf.Write(aliasBytes[:])

	return PadPacket(buf.Bytes())
}

// ParseHeartbeat decodes a TypeHeartbeat packet
func ParseHeartbeat(p RawPacket) (HeartbeatPayload, error) {
	if !bytes.Equal(p[0:4], MagicBytes[:]) {
		return HeartbeatPayload{}, errors.New("invalid magic bytes")
	}
	if p[4] != TypeHeartbeat {
		return HeartbeatPayload{}, errors.New("not a heartbeat packet")
	}

	hb := HeartbeatPayload{
		Subtype:   p[5],
		Timestamp: int64(binary.BigEndian.Uint64(p[38:46])),
		Port:      binary.BigEndian.Uint16(p[46:48]),
	}
	copy(hb.SenderPub[:], p[6:38])

	aliasRaw := bytes.TrimRight(p[48:80], "\x00")
	hb.Alias = string(aliasRaw)

	return hb, nil
}

// DHTQueryPayload represents a FindNode lookup query
type DHTQueryPayload struct {
	SenderPub [32]byte // Querier BoxPub
	Port      uint16   // Querier UDP listen port
	TargetPub [32]byte // Target public key for nearest neighbor search
	Alias     string   // Querier alias
}

// DHTNeighbor represents a peer contact record returned in a DHT response
type DHTNeighbor struct {
	BoxPub [32]byte
	IP     net.IP // IPv4 (4-byte) or IPv6 (16-byte)
	Port   uint16
	Alias  string
}

// DHTResponsePayload represents a response containing closest neighbors
type DHTResponsePayload struct {
	ResponderPub [32]byte
	Neighbors    []DHTNeighbor
}

// EncodeDHTQuery creates a 1280-byte DHT FindNode query packet
func EncodeDHTQuery(senderPub [32]byte, port uint16, targetPub [32]byte, alias string) (RawPacket, error) {
	buf := new(bytes.Buffer)
	buf.Write(MagicBytes[:])
	buf.WriteByte(TypeDHTQuery)
	buf.Write(senderPub[:])

	portBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(portBytes, port)
	buf.Write(portBytes)

	buf.Write(targetPub[:])

	var aliasBytes [32]byte
	copy(aliasBytes[:], []byte(alias))
	buf.Write(aliasBytes[:])

	return PadPacket(buf.Bytes())
}

// ParseDHTQuery parses a TypeDHTQuery packet
func ParseDHTQuery(p RawPacket) (DHTQueryPayload, error) {
	if !bytes.Equal(p[0:4], MagicBytes[:]) {
		return DHTQueryPayload{}, errors.New("invalid magic bytes")
	}
	if p[4] != TypeDHTQuery {
		return DHTQueryPayload{}, errors.New("not a dht query packet")
	}

	q := DHTQueryPayload{
		Port: binary.BigEndian.Uint16(p[37:39]),
	}
	copy(q.SenderPub[:], p[5:37])
	copy(q.TargetPub[:], p[39:71])

	aliasRaw := bytes.TrimRight(p[71:103], "\x00")
	q.Alias = string(aliasRaw)
	return q, nil
}

// EncodeDHTResponse encodes closest neighbors into a 1280-byte packet
func EncodeDHTResponse(responderPub [32]byte, neighbors []DHTNeighbor) (RawPacket, error) {
	buf := new(bytes.Buffer)
	buf.Write(MagicBytes[:])
	buf.WriteByte(TypeDHTResponse)
	buf.Write(responderPub[:])

	// Limit to max neighbors that fit (up to 16)
	count := len(neighbors)
	if count > 16 {
		count = 16
	}

	countBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(countBytes, uint16(count))
	buf.Write(countBytes)

	for i := 0; i < count; i++ {
		n := neighbors[i]
		buf.Write(n.BoxPub[:])

		// IP representation: always 16 bytes (net.IP.To16())
		ip16 := n.IP.To16()
		if ip16 == nil {
			ip16 = net.IPv4zero.To16()
		}
		buf.Write(ip16)

		portBytes := make([]byte, 2)
		binary.BigEndian.PutUint16(portBytes, n.Port)
		buf.Write(portBytes)

		var aliasBytes [16]byte
		copy(aliasBytes[:], []byte(n.Alias))
		buf.Write(aliasBytes[:])
	}

	return PadPacket(buf.Bytes())
}

// ParseDHTResponse parses a TypeDHTResponse packet
func ParseDHTResponse(p RawPacket) (DHTResponsePayload, error) {
	if !bytes.Equal(p[0:4], MagicBytes[:]) {
		return DHTResponsePayload{}, errors.New("invalid magic bytes")
	}
	if p[4] != TypeDHTResponse {
		return DHTResponsePayload{}, errors.New("not a dht response packet")
	}

	resp := DHTResponsePayload{}
	copy(resp.ResponderPub[:], p[5:37])

	count := int(binary.BigEndian.Uint16(p[37:39]))
	offset := 39
	// Each neighbor record is 32 + 16 + 2 + 16 = 66 bytes
	const recordSize = 66
	for i := 0; i < count && offset+recordSize <= PacketSize; i++ {
		var n DHTNeighbor
		copy(n.BoxPub[:], p[offset:offset+32])
		offset += 32

		ipBytes := make([]byte, 16)
		copy(ipBytes, p[offset:offset+16])
		n.IP = net.IP(ipBytes)
		if ip4 := n.IP.To4(); ip4 != nil {
			n.IP = ip4
		}
		offset += 16

		n.Port = binary.BigEndian.Uint16(p[offset : offset+2])
		offset += 2

		aliasRaw := bytes.TrimRight(p[offset:offset+16], "\x00")
		n.Alias = string(aliasRaw)
		offset += 16

		resp.Neighbors = append(resp.Neighbors, n)
	}

	return resp, nil
}

// TopicMessagePayload represents a decoded TypeTopicMessage frame.
type TopicMessagePayload struct {
	MessageID [32]byte
	SignPub   [32]byte
	BoxPub    [32]byte
	Timestamp int64
	Signature [64]byte
	Alias     string
	Topic     string
	Payload   []byte
}

// ComputeTopicSignData constructs the canonical binary preimage for Ed25519 signature verification.
func ComputeTopicSignData(topic string, timestamp int64, boxPub [32]byte, payload []byte) []byte {
	buf := new(bytes.Buffer)
	buf.WriteString("ZOTH_TOPIC_SIG:")
	buf.WriteString(topic)
	buf.WriteByte(':')
	timeBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(timeBytes, uint64(timestamp))
	buf.Write(timeBytes)
	buf.Write(boxPub[:])
	buf.Write(payload)
	return buf.Bytes()
}

// EncodeTopicMessage serializes a signed Topic GossipSub message into a 1280-byte constant frame.
func EncodeTopicMessage(signPriv ed25519.PrivateKey, boxPub [32]byte, alias string, topic string, timestamp int64, payload []byte) (RawPacket, error) {
	if len(topic) == 0 || len(topic) > 64 {
		return RawPacket{}, fmt.Errorf("invalid topic length: %d (must be 1-64)", len(topic))
	}
	if len(payload) > 900 {
		return RawPacket{}, fmt.Errorf("payload exceeds maximum topic packet size (%d > 900)", len(payload))
	}

	signPub := signPriv.Public().(ed25519.PublicKey)
	var signPub32 [32]byte
	copy(signPub32[:], signPub)

	signData := ComputeTopicSignData(topic, timestamp, boxPub, payload)
	sig := ed25519.Sign(signPriv, signData)
	var sig64 [64]byte
	copy(sig64[:], sig)

	msgID := sha256.Sum256(append(signData, sig...))

	buf := new(bytes.Buffer)
	buf.Write(MagicBytes[:])          // 4 bytes: ZOTH
	buf.WriteByte(TypeTopicMessage)    // 1 byte: 0x09
	buf.Write(msgID[:])               // 32 bytes
	buf.Write(signPub32[:])           // 32 bytes
	buf.Write(boxPub[:])              // 32 bytes

	timeBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(timeBytes, uint64(timestamp))
	buf.Write(timeBytes)              // 8 bytes

	buf.Write(sig64[:])               // 64 bytes

	var aliasBytes [32]byte
	copy(aliasBytes[:], []byte(alias))
	buf.Write(aliasBytes[:])          // 32 bytes

	topicLenBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(topicLenBytes, uint16(len(topic)))
	buf.Write(topicLenBytes)          // 2 bytes
	buf.WriteString(topic)            // len(topic) bytes

	payloadLenBytes := make([]byte, 2)
	binary.BigEndian.PutUint16(payloadLenBytes, uint16(len(payload)))
	buf.Write(payloadLenBytes)        // 2 bytes
	buf.Write(payload)                // len(payload) bytes

	return PadPacket(buf.Bytes())
}

// ParseTopicMessage parses and verifies a signed TypeTopicMessage frame.
func ParseTopicMessage(p RawPacket) (TopicMessagePayload, error) {
	if !bytes.Equal(p[0:4], MagicBytes[:]) {
		return TopicMessagePayload{}, errors.New("invalid magic bytes")
	}
	if p[4] != TypeTopicMessage {
		return TopicMessagePayload{}, errors.New("not a topic message packet")
	}

	var tmp TopicMessagePayload
	copy(tmp.MessageID[:], p[5:37])
	copy(tmp.SignPub[:], p[37:69])
	copy(tmp.BoxPub[:], p[69:101])
	tmp.Timestamp = int64(binary.BigEndian.Uint64(p[101:109]))
	copy(tmp.Signature[:], p[109:173])

	aliasRaw := bytes.TrimRight(p[173:205], "\x00")
	tmp.Alias = string(aliasRaw)

	offset := 205
	if offset+2 > PacketSize {
		return TopicMessagePayload{}, errors.New("corrupt packet: truncated topic length")
	}
	topicLen := int(binary.BigEndian.Uint16(p[offset : offset+2]))
	offset += 2

	if offset+topicLen+2 > PacketSize {
		return TopicMessagePayload{}, errors.New("corrupt packet: invalid topic length")
	}
	tmp.Topic = string(p[offset : offset+topicLen])
	offset += topicLen

	payloadLen := int(binary.BigEndian.Uint16(p[offset : offset+2]))
	offset += 2

	if offset+payloadLen > PacketSize {
		return TopicMessagePayload{}, errors.New("corrupt packet: invalid payload length")
	}
	tmp.Payload = make([]byte, payloadLen)
	copy(tmp.Payload, p[offset:offset+payloadLen])

	// Validate ambient Ed25519 signature
	signData := ComputeTopicSignData(tmp.Topic, tmp.Timestamp, tmp.BoxPub, tmp.Payload)
	if !ed25519.Verify(tmp.SignPub[:], signData, tmp.Signature[:]) {
		return TopicMessagePayload{}, errors.New("invalid ed25519 signature on topic message")
	}

	return tmp, nil
}

// RoomBroadcastPayload represents a decoded, AEAD-authenticated, and Ed25519-verified
// nearby group room broadcast message carried inside a constant 1,280-byte frame.
type RoomBroadcastPayload struct {
	RoomTag   [8]byte
	MsgID     [16]byte
	Timestamp int64 // Unix milliseconds
	BoxPub    [32]byte
	SignPub   [32]byte
	Alias     string
	Room      string
	Body      string
	Signature [64]byte
}

func computeRoomBroadcastSignData(roomTag [8]byte, msgID [16]byte, tsMs int64, boxPub, signPub [32]byte, alias, room, body string) []byte {
	buf := make([]byte, 0, 128+len(alias)+len(room)+len(body))
	buf = append(buf, []byte("ZOTH_ROOM_SIG_V1:")...)
	buf = append(buf, roomTag[:]...)
	buf = append(buf, msgID[:]...)
	var tsBytes [8]byte
	binary.BigEndian.PutUint64(tsBytes[:], uint64(tsMs))
	buf = append(buf, tsBytes[:]...)
	buf = append(buf, boxPub[:]...)
	buf = append(buf, signPub[:]...)
	buf = append(buf, byte(len(alias)))
	buf = append(buf, []byte(alias)...)
	buf = append(buf, byte(len(room)))
	buf = append(buf, []byte(room)...)
	var bodyLen [2]byte
	binary.BigEndian.PutUint16(bodyLen[:], uint16(len(body)))
	buf = append(buf, bodyLen[:]...)
	buf = append(buf, []byte(body)...)
	return buf
}

// EncodeRoomBroadcast signs a nearby group chat message with the sender's Ed25519 key
// and seals the entire inner envelope with ChaCha20-Poly1305 AEAD under roomKey inside
// a constant 1,280-byte wire frame.
//
// Wire layout:
//   [0:4]   Magic ('ZOTH')
//   [4]     TypeRoomBroadcast (0x0A)
//   [5:13]  RoomTag (8B)
//   [13:25] Nonce (12B CSPRNG)
//   [25:27] CipherLen (uint16 big-endian)
//   [27:27+CipherLen] ChaCha20-Poly1305 ciphertext (AAD = frame[0:25])
//   [27+CipherLen:1280] CSPRNG random padding
func EncodeRoomBroadcast(
	signPriv ed25519.PrivateKey,
	boxPub [32]byte,
	roomKey [32]byte,
	roomTag [8]byte,
	alias string,
	room string,
	body string,
	tsMs int64,
	msgID [16]byte,
) (RawPacket, [16]byte, error) {
	if len(signPriv) != ed25519.PrivateKeySize {
		return RawPacket{}, msgID, errors.New("invalid ed25519 private key size")
	}
	if len(room) == 0 || len(room) > 32 {
		return RawPacket{}, msgID, errors.New("room name must be 1..32 bytes")
	}
	if len(alias) > 32 {
		alias = alias[:32]
	}
	if len(body) == 0 || len(body) > 850 {
		return RawPacket{}, msgID, fmt.Errorf("room message length %d out of range (1..850)", len(body))
	}
	if tsMs <= 0 {
		tsMs = time.Now().UnixMilli()
	}

	zeroID := true
	for _, b := range msgID {
		if b != 0 {
			zeroID = false
			break
		}
	}
	if zeroID {
		if _, err := io.ReadFull(rand.Reader, msgID[:]); err != nil {
			return RawPacket{}, msgID, fmt.Errorf("failed to generate room message id: %w", err)
		}
	}

	signPub := signPriv.Public().(ed25519.PublicKey)
	var signPub32 [32]byte
	copy(signPub32[:], signPub)

	preimage := computeRoomBroadcastSignData(roomTag, msgID, tsMs, boxPub, signPub32, alias, room, body)
	sig := ed25519.Sign(signPriv, preimage)

	// Inner plaintext: MsgID(16) + TS(8) + BoxPub(32) + SignPub(32) + AliasLen(1)+Alias + RoomLen(1)+Room + BodyLen(2)+Body + Sig(64)
	plain := new(bytes.Buffer)
	plain.Write(msgID[:])
	var tsBytes [8]byte
	binary.BigEndian.PutUint64(tsBytes[:], uint64(tsMs))
	plain.Write(tsBytes[:])
	plain.Write(boxPub[:])
	plain.Write(signPub32[:])
	plain.WriteByte(byte(len(alias)))
	plain.WriteString(alias)
	plain.WriteByte(byte(len(room)))
	plain.WriteString(room)
	var bLen [2]byte
	binary.BigEndian.PutUint16(bLen[:], uint16(len(body)))
	plain.Write(bLen[:])
	plain.WriteString(body)
	plain.Write(sig)

	nonce, err := crypto.GenerateRandomBytes(12)
	if err != nil {
		return RawPacket{}, msgID, err
	}

	header := make([]byte, 25)
	copy(header[0:4], MagicBytes[:])
	header[4] = TypeRoomBroadcast
	copy(header[5:13], roomTag[:])
	copy(header[13:25], nonce)

	ciphertext, err := crypto.EncryptChaCha(roomKey, nonce, plain.Bytes(), header)
	if err != nil {
		return RawPacket{}, msgID, fmt.Errorf("room broadcast aead encrypt failed: %w", err)
	}
	if 27+len(ciphertext) > PacketSize {
		return RawPacket{}, msgID, fmt.Errorf("room broadcast exceeds 1280B MTU (%d bytes)", 27+len(ciphertext))
	}

	buf := new(bytes.Buffer)
	buf.Write(header)
	var cLen [2]byte
	binary.BigEndian.PutUint16(cLen[:], uint16(len(ciphertext)))
	buf.Write(cLen[:])
	buf.Write(ciphertext)

	pkt, err := PadPacket(buf.Bytes())
	return pkt, msgID, err
}

// DecodeRoomBroadcast decrypts a 1,280-byte TypeRoomBroadcast frame using roomKey,
// verifies its Poly1305 AEAD tag, and strictly verifies the sender's Ed25519 signature.
func DecodeRoomBroadcast(p RawPacket, roomKey [32]byte, expectedTag [8]byte) (*RoomBroadcastPayload, error) {
	if !bytes.Equal(p[0:4], MagicBytes[:]) {
		return nil, errors.New("invalid magic bytes")
	}
	if p[4] != TypeRoomBroadcast {
		return nil, errors.New("not a room broadcast packet")
	}
	var roomTag [8]byte
	copy(roomTag[:], p[5:13])
	if roomTag != expectedTag {
		return nil, errors.New("room key tag mismatch")
	}
	nonce := p[13:25]
	cipherLen := int(binary.BigEndian.Uint16(p[25:27]))
	if cipherLen < 16 || 27+cipherLen > PacketSize {
		return nil, errors.New("corrupt room broadcast ciphertext length")
	}

	aad := p[0:25]
	plain, err := crypto.DecryptChaCha(roomKey, nonce, p[27:27+cipherLen], aad)
	if err != nil {
		return nil, fmt.Errorf("room broadcast aead decryption failed: %w", err)
	}

	// Minimum inner size: 16+8+32+32+1+1+2+64 = 156 bytes
	if len(plain) < 156 {
		return nil, errors.New("truncated room broadcast plaintext")
	}
	out := &RoomBroadcastPayload{RoomTag: roomTag}
	offset := 0
	copy(out.MsgID[:], plain[offset:offset+16])
	offset += 16
	out.Timestamp = int64(binary.BigEndian.Uint64(plain[offset : offset+8]))
	offset += 8
	copy(out.BoxPub[:], plain[offset:offset+32])
	offset += 32
	copy(out.SignPub[:], plain[offset:offset+32])
	offset += 32

	aliasLen := int(plain[offset])
	offset++
	if offset+aliasLen+1 > len(plain) {
		return nil, errors.New("corrupt room broadcast alias length")
	}
	out.Alias = string(plain[offset : offset+aliasLen])
	offset += aliasLen

	roomLen := int(plain[offset])
	offset++
	if offset+roomLen+2 > len(plain) {
		return nil, errors.New("corrupt room broadcast room length")
	}
	out.Room = string(plain[offset : offset+roomLen])
	offset += roomLen

	bodyLen := int(binary.BigEndian.Uint16(plain[offset : offset+2]))
	offset += 2
	if offset+bodyLen+64 != len(plain) {
		return nil, errors.New("corrupt room broadcast body or signature length")
	}
	out.Body = string(plain[offset : offset+bodyLen])
	offset += bodyLen
	copy(out.Signature[:], plain[offset:offset+64])

	preimage := computeRoomBroadcastSignData(out.RoomTag, out.MsgID, out.Timestamp, out.BoxPub, out.SignPub, out.Alias, out.Room, out.Body)
	if !ed25519.Verify(out.SignPub[:], preimage, out.Signature[:]) {
		return nil, errors.New("invalid ed25519 sender signature on room broadcast")
	}
	return out, nil
}

// FileChunkPayload represents a decoded, ChaCha20-Poly1305 AEAD-authenticated, and
// Ed25519-verified TypeFileChunk (0x0B) wire frame.
type FileChunkPayload struct {
	Scope       byte     // FileScopeDM (0x01) or FileScopeRoom (0x02)
	Kind        byte     // FileChunkMeta (0x01) or FileChunkData (0x02)
	RoomTag     [8]byte  // 8-byte room key tag (FileScopeRoom)
	FileID      [16]byte // Unique transfer ID
	ChunkIndex  uint32   // 0-based chunk index (FileChunkData)
	TotalChunks uint32   // Total number of data chunks
	TotalSize   uint32   // Total plaintext file size in bytes (FileChunkMeta)
	FileSHA256  [32]byte // SHA-256 digest of complete reassembled file
	Timestamp   int64    // Unix milliseconds (FileChunkMeta)
	BoxPub      [32]byte // Sender X25519 public key
	SignPub     [32]byte // Sender Ed25519 public key
	Alias       string   // Sender stealth alias (FileChunkMeta)
	Room        string   // Target room name (FileChunkMeta, FileScopeRoom)
	FileName    string   // File name (FileChunkMeta)
	MimeType    string   // MIME type (FileChunkMeta)
	Data        []byte   // Raw chunk slice (FileChunkData)
	Signature   [64]byte // Sender Ed25519 signature over canonical preimage
}

func computeFileMetaSignData(
	scope byte, roomTag [8]byte, fileID [16]byte,
	totalChunks, totalSize uint32, fileSHA256 [32]byte, tsMs int64,
	boxPub, signPub [32]byte, alias, room, fileName, mimeType string,
) []byte {
	buf := make([]byte, 0, 160+len(alias)+len(room)+len(fileName)+len(mimeType))
	buf = append(buf, []byte("ZOTH_FILE_META_V1:")...)
	buf = append(buf, scope)
	buf = append(buf, roomTag[:]...)
	buf = append(buf, fileID[:]...)
	var u32 [4]byte
	binary.BigEndian.PutUint32(u32[:], totalChunks)
	buf = append(buf, u32[:]...)
	binary.BigEndian.PutUint32(u32[:], totalSize)
	buf = append(buf, u32[:]...)
	buf = append(buf, fileSHA256[:]...)
	var tsBytes [8]byte
	binary.BigEndian.PutUint64(tsBytes[:], uint64(tsMs))
	buf = append(buf, tsBytes[:]...)
	buf = append(buf, boxPub[:]...)
	buf = append(buf, signPub[:]...)
	buf = append(buf, byte(len(alias)))
	buf = append(buf, []byte(alias)...)
	buf = append(buf, byte(len(room)))
	buf = append(buf, []byte(room)...)
	buf = append(buf, byte(len(fileName)))
	buf = append(buf, []byte(fileName)...)
	buf = append(buf, byte(len(mimeType)))
	buf = append(buf, []byte(mimeType)...)
	return buf
}

func computeFileDataSignData(
	scope byte, roomTag [8]byte, fileID [16]byte,
	chunkIndex, totalChunks uint32, fileSHA256 [32]byte,
	boxPub, signPub [32]byte, data []byte,
) []byte {
	buf := make([]byte, 0, 140+len(data))
	buf = append(buf, []byte("ZOTH_FILE_DATA_V1:")...)
	buf = append(buf, scope)
	buf = append(buf, roomTag[:]...)
	buf = append(buf, fileID[:]...)
	var u32 [4]byte
	binary.BigEndian.PutUint32(u32[:], chunkIndex)
	buf = append(buf, u32[:]...)
	binary.BigEndian.PutUint32(u32[:], totalChunks)
	buf = append(buf, u32[:]...)
	buf = append(buf, fileSHA256[:]...)
	buf = append(buf, boxPub[:]...)
	buf = append(buf, signPub[:]...)
	var dLen [2]byte
	binary.BigEndian.PutUint16(dLen[:], uint16(len(data)))
	buf = append(buf, dLen[:]...)
	buf = append(buf, data...)
	return buf
}

func sealFileChunkFrame(scope byte, boxPub [32]byte, roomTag [8]byte, aeadKey [32]byte, innerPlain []byte) (RawPacket, error) {
	if scope != FileScopeDM && scope != FileScopeRoom {
		return RawPacket{}, errors.New("invalid file chunk scope")
	}
	nonce, err := crypto.GenerateRandomBytes(12)
	if err != nil {
		return RawPacket{}, err
	}
	header := make([]byte, 58)
	copy(header[0:4], MagicBytes[:])
	header[4] = TypeFileChunk
	header[5] = scope
	copy(header[6:38], boxPub[:])
	copy(header[38:46], roomTag[:])
	copy(header[46:58], nonce)

	ciphertext, err := crypto.EncryptChaCha(aeadKey, nonce, innerPlain, header)
	if err != nil {
		return RawPacket{}, fmt.Errorf("file chunk aead encrypt failed: %w", err)
	}
	if 60+len(ciphertext) > PacketSize {
		return RawPacket{}, fmt.Errorf("file chunk exceeds 1280B MTU (%d bytes)", 60+len(ciphertext))
	}

	buf := new(bytes.Buffer)
	buf.Write(header)
	var cLen [2]byte
	binary.BigEndian.PutUint16(cLen[:], uint16(len(ciphertext)))
	buf.Write(cLen[:])
	buf.Write(ciphertext)
	return PadPacket(buf.Bytes())
}

// EncodeFileMetaChunk encodes and signs a TypeFileChunk (0x0B) metadata manifest frame
// sealed under ChaCha20-Poly1305 AEAD inside a constant 1,280-byte wire frame.
func EncodeFileMetaChunk(
	signPriv ed25519.PrivateKey,
	boxPub [32]byte,
	aeadKey [32]byte,
	scope byte,
	roomTag [8]byte,
	fileID [16]byte,
	totalChunks uint32,
	totalSize uint32,
	fileSHA256 [32]byte,
	alias string,
	room string,
	fileName string,
	mimeType string,
	tsMs int64,
) (RawPacket, error) {
	if len(signPriv) != ed25519.PrivateKeySize {
		return RawPacket{}, errors.New("invalid ed25519 private key size")
	}
	if totalSize == 0 || totalSize > MaxFileDropBytes {
		return RawPacket{}, fmt.Errorf("file size %d out of range (1..%d)", totalSize, MaxFileDropBytes)
	}
	if totalChunks == 0 || totalChunks > MaxFileDropChunks {
		return RawPacket{}, fmt.Errorf("total chunks %d out of range (1..%d)", totalChunks, MaxFileDropChunks)
	}
	if len(alias) > 32 {
		alias = alias[:32]
	}
	if len(room) > 32 {
		room = room[:32]
	}
	if len(fileName) == 0 {
		fileName = "drop.bin"
	}
	if len(fileName) > 128 {
		fileName = fileName[:128]
	}
	if len(mimeType) == 0 {
		mimeType = "application/octet-stream"
	}
	if len(mimeType) > 64 {
		mimeType = mimeType[:64]
	}
	if tsMs <= 0 {
		tsMs = time.Now().UnixMilli()
	}

	signPub := signPriv.Public().(ed25519.PublicKey)
	var signPub32 [32]byte
	copy(signPub32[:], signPub)

	preimage := computeFileMetaSignData(scope, roomTag, fileID, totalChunks, totalSize, fileSHA256, tsMs, boxPub, signPub32, alias, room, fileName, mimeType)
	sig := ed25519.Sign(signPriv, preimage)

	plain := new(bytes.Buffer)
	plain.WriteByte(FileChunkMeta)
	plain.Write(fileID[:])
	var u32 [4]byte
	binary.BigEndian.PutUint32(u32[:], totalChunks)
	plain.Write(u32[:])
	binary.BigEndian.PutUint32(u32[:], totalSize)
	plain.Write(u32[:])
	plain.Write(fileSHA256[:])
	var tsBytes [8]byte
	binary.BigEndian.PutUint64(tsBytes[:], uint64(tsMs))
	plain.Write(tsBytes[:])
	plain.Write(signPub32[:])
	plain.WriteByte(byte(len(alias)))
	plain.WriteString(alias)
	plain.WriteByte(byte(len(room)))
	plain.WriteString(room)
	plain.WriteByte(byte(len(fileName)))
	plain.WriteString(fileName)
	plain.WriteByte(byte(len(mimeType)))
	plain.WriteString(mimeType)
	plain.Write(sig)

	return sealFileChunkFrame(scope, boxPub, roomTag, aeadKey, plain.Bytes())
}

// EncodeFileDataChunk encodes and signs a TypeFileChunk (0x0B) encrypted data slice
// (up to 1,024 bytes) inside a constant 1,280-byte wire frame.
func EncodeFileDataChunk(
	signPriv ed25519.PrivateKey,
	boxPub [32]byte,
	aeadKey [32]byte,
	scope byte,
	roomTag [8]byte,
	fileID [16]byte,
	chunkIndex uint32,
	totalChunks uint32,
	fileSHA256 [32]byte,
	data []byte,
) (RawPacket, error) {
	if len(signPriv) != ed25519.PrivateKeySize {
		return RawPacket{}, errors.New("invalid ed25519 private key size")
	}
	if len(data) == 0 || len(data) > MaxFileChunkPayload {
		return RawPacket{}, fmt.Errorf("file chunk data length %d out of range (1..%d)", len(data), MaxFileChunkPayload)
	}
	if totalChunks == 0 || totalChunks > MaxFileDropChunks || chunkIndex >= totalChunks {
		return RawPacket{}, fmt.Errorf("invalid chunk index %d/%d", chunkIndex, totalChunks)
	}

	signPub := signPriv.Public().(ed25519.PublicKey)
	var signPub32 [32]byte
	copy(signPub32[:], signPub)

	preimage := computeFileDataSignData(scope, roomTag, fileID, chunkIndex, totalChunks, fileSHA256, boxPub, signPub32, data)
	sig := ed25519.Sign(signPriv, preimage)

	plain := new(bytes.Buffer)
	plain.WriteByte(FileChunkData)
	plain.Write(fileID[:])
	var u32 [4]byte
	binary.BigEndian.PutUint32(u32[:], chunkIndex)
	plain.Write(u32[:])
	binary.BigEndian.PutUint32(u32[:], totalChunks)
	plain.Write(u32[:])
	plain.Write(fileSHA256[:])
	plain.Write(signPub32[:])
	var dLen [2]byte
	binary.BigEndian.PutUint16(dLen[:], uint16(len(data)))
	plain.Write(dLen[:])
	plain.Write(data)
	plain.Write(sig)

	return sealFileChunkFrame(scope, boxPub, roomTag, aeadKey, plain.Bytes())
}

// PeekFileChunkHeader extracts the unencrypted outer routing metadata of a TypeFileChunk
// frame so the receiver can select the proper pairwise/ephemeral or room AEAD key.
func PeekFileChunkHeader(p RawPacket) (scope byte, senderBoxPub [32]byte, roomTag [8]byte, err error) {
	if !bytes.Equal(p[0:4], MagicBytes[:]) {
		return 0, senderBoxPub, roomTag, errors.New("invalid magic bytes")
	}
	if p[4] != TypeFileChunk {
		return 0, senderBoxPub, roomTag, errors.New("not a file chunk packet")
	}
	scope = p[5]
	if scope != FileScopeDM && scope != FileScopeRoom {
		return 0, senderBoxPub, roomTag, errors.New("unknown file chunk scope")
	}
	copy(senderBoxPub[:], p[6:38])
	copy(roomTag[:], p[38:46])
	return scope, senderBoxPub, roomTag, nil
}

// DecodeFileChunk decrypts a 1,280-byte TypeFileChunk (0x0B) frame using aeadKey,
// verifies its Poly1305 AEAD tag bound to the outer header, and strictly verifies the
// sender's Ed25519 signature over the canonical file metadata or data chunk preimage.
func DecodeFileChunk(p RawPacket, aeadKey [32]byte, expectedScope byte, expectedRoomTag [8]byte) (*FileChunkPayload, error) {
	scope, boxPub, roomTag, err := PeekFileChunkHeader(p)
	if err != nil {
		return nil, err
	}
	if expectedScope != 0 && scope != expectedScope {
		return nil, errors.New("file chunk scope mismatch")
	}
	if scope == FileScopeRoom && roomTag != expectedRoomTag {
		return nil, errors.New("file chunk room tag mismatch")
	}

	nonce := p[46:58]
	cipherLen := int(binary.BigEndian.Uint16(p[58:60]))
	if cipherLen < 16 || 60+cipherLen > PacketSize {
		return nil, errors.New("corrupt file chunk ciphertext length")
	}

	aad := p[0:58]
	plain, err := crypto.DecryptChaCha(aeadKey, nonce, p[60:60+cipherLen], aad)
	if err != nil {
		return nil, fmt.Errorf("file chunk aead decryption failed: %w", err)
	}
	if len(plain) < 1 {
		return nil, errors.New("empty file chunk plaintext")
	}

	out := &FileChunkPayload{
		Scope:   scope,
		Kind:    plain[0],
		RoomTag: roomTag,
		BoxPub:  boxPub,
	}

	switch out.Kind {
	case FileChunkMeta:
		// Minimum size: 1 + 16 + 4 + 4 + 32 + 8 + 32 + 4 len bytes + 64 sig = 165
		if len(plain) < 165 {
			return nil, errors.New("truncated file meta chunk")
		}
		off := 1
		copy(out.FileID[:], plain[off:off+16])
		off += 16
		out.TotalChunks = binary.BigEndian.Uint32(plain[off : off+4])
		off += 4
		out.TotalSize = binary.BigEndian.Uint32(plain[off : off+4])
		off += 4
		copy(out.FileSHA256[:], plain[off:off+32])
		off += 32
		out.Timestamp = int64(binary.BigEndian.Uint64(plain[off : off+8]))
		off += 8
		copy(out.SignPub[:], plain[off:off+32])
		off += 32

		if out.TotalSize == 0 || out.TotalSize > MaxFileDropBytes || out.TotalChunks == 0 || out.TotalChunks > MaxFileDropChunks {
			return nil, errors.New("file meta size or chunk bounds invalid")
		}

		readStr := func(maxLen int) (string, error) {
			if off+1 > len(plain) {
				return "", errors.New("truncated string length in file meta")
			}
			l := int(plain[off])
			off++
			if l > maxLen || off+l > len(plain) {
				return "", errors.New("corrupt string length in file meta")
			}
			s := string(plain[off : off+l])
			off += l
			return s, nil
		}
		if out.Alias, err = readStr(32); err != nil {
			return nil, err
		}
		if out.Room, err = readStr(32); err != nil {
			return nil, err
		}
		if out.FileName, err = readStr(128); err != nil {
			return nil, err
		}
		if out.MimeType, err = readStr(64); err != nil {
			return nil, err
		}
		if off+64 != len(plain) {
			return nil, errors.New("corrupt file meta signature length")
		}
		copy(out.Signature[:], plain[off:off+64])

		preimage := computeFileMetaSignData(out.Scope, out.RoomTag, out.FileID, out.TotalChunks, out.TotalSize, out.FileSHA256, out.Timestamp, out.BoxPub, out.SignPub, out.Alias, out.Room, out.FileName, out.MimeType)
		if !ed25519.Verify(out.SignPub[:], preimage, out.Signature[:]) {
			return nil, errors.New("invalid ed25519 signature on file meta chunk")
		}
		return out, nil

	case FileChunkData:
		// Minimum size: 1 + 16 + 4 + 4 + 32 + 32 + 2 + 1 + 64 = 156
		if len(plain) < 156 {
			return nil, errors.New("truncated file data chunk")
		}
		off := 1
		copy(out.FileID[:], plain[off:off+16])
		off += 16
		out.ChunkIndex = binary.BigEndian.Uint32(plain[off : off+4])
		off += 4
		out.TotalChunks = binary.BigEndian.Uint32(plain[off : off+4])
		off += 4
		copy(out.FileSHA256[:], plain[off:off+32])
		off += 32
		copy(out.SignPub[:], plain[off:off+32])
		off += 32

		if out.TotalChunks == 0 || out.TotalChunks > MaxFileDropChunks || out.ChunkIndex >= out.TotalChunks {
			return nil, errors.New("file data chunk index out of bounds")
		}

		dataLen := int(binary.BigEndian.Uint16(plain[off : off+2]))
		off += 2
		if dataLen == 0 || dataLen > MaxFileChunkPayload || off+dataLen+64 != len(plain) {
			return nil, errors.New("corrupt file data chunk length")
		}
		out.Data = make([]byte, dataLen)
		copy(out.Data, plain[off:off+dataLen])
		off += dataLen
		copy(out.Signature[:], plain[off:off+64])

		preimage := computeFileDataSignData(out.Scope, out.RoomTag, out.FileID, out.ChunkIndex, out.TotalChunks, out.FileSHA256, out.BoxPub, out.SignPub, out.Data)
		if !ed25519.Verify(out.SignPub[:], preimage, out.Signature[:]) {
			return nil, errors.New("invalid ed25519 signature on file data chunk")
		}
		return out, nil

	default:
		return nil, errors.New("unknown file chunk kind")
	}
}
