package onion

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"testing"
	"time"

	"github.com/1nc0gn30/zothnet/pkg/crypto"
)

func TestFileChunkAEADAndEd25519Roundtrip(t *testing.T) {
	signPub, signPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	aliceBoxPub, aliceBoxPriv, err := crypto.GenerateEphemeralKeypair()
	if err != nil {
		t.Fatal(err)
	}
	bobBoxPub, bobBoxPriv, err := crypto.GenerateEphemeralKeypair()
	if err != nil {
		t.Fatal(err)
	}

	dmKeyAlice, err := crypto.DerivePairwiseAEADKey(aliceBoxPriv, bobBoxPub, aliceBoxPub)
	if err != nil {
		t.Fatal(err)
	}
	dmKeyBob, err := crypto.DerivePairwiseAEADKey(bobBoxPriv, aliceBoxPub, bobBoxPub)
	if err != nil {
		t.Fatal(err)
	}
	if dmKeyAlice != dmKeyBob {
		t.Fatal("pairwise DM keys diverged")
	}

	// Build a multi-chunk payload (~2.5 KiB = 3 chunks)
	rawFile := make([]byte, 2500)
	if _, err := rand.Read(rawFile); err != nil {
		t.Fatal(err)
	}
	fileSum := sha256.Sum256(rawFile)
	var fileID [16]byte
	if _, err := rand.Read(fileID[:]); err != nil {
		t.Fatal(err)
	}

	totalChunks := uint32((len(rawFile) + MaxFileChunkPayload - 1) / MaxFileChunkPayload)
	tsMs := time.Now().UnixMilli()

	// 1. DM Meta + Data chunks
	metaPkt, err := EncodeFileMetaChunk(
		signPriv, aliceBoxPub, dmKeyAlice,
		FileScopeDM, [8]byte{}, fileID,
		totalChunks, uint32(len(rawFile)), fileSum,
		"Spectral-Alpha", "", "mesh-blueprint.bin", "application/octet-stream", tsMs,
	)
	if err != nil {
		t.Fatalf("EncodeFileMetaChunk DM failed: %v", err)
	}
	if len(metaPkt) != PacketSize {
		t.Fatalf("expected constant %dB frame, got %d", PacketSize, len(metaPkt))
	}

	scope, senderPub, _, err := PeekFileChunkHeader(metaPkt)
	if err != nil {
		t.Fatalf("PeekFileChunkHeader failed: %v", err)
	}
	if scope != FileScopeDM || senderPub != aliceBoxPub {
		t.Fatalf("unexpected header peek: scope=%d", scope)
	}

	decMeta, err := DecodeFileChunk(metaPkt, dmKeyBob, FileScopeDM, [8]byte{})
	if err != nil {
		t.Fatalf("DecodeFileChunk DM meta failed: %v", err)
	}
	if decMeta.Kind != FileChunkMeta || decMeta.FileID != fileID || decMeta.FileSHA256 != fileSum ||
		decMeta.TotalChunks != totalChunks || decMeta.TotalSize != uint32(len(rawFile)) ||
		decMeta.FileName != "mesh-blueprint.bin" || decMeta.Alias != "Spectral-Alpha" {
		t.Fatalf("decoded DM meta mismatch: %+v", decMeta)
	}
	if !bytes.Equal(decMeta.SignPub[:], signPub) {
		t.Fatal("decoded SignPub mismatch")
	}

	// Reassemble all data chunks
	reassembled := make([]byte, 0, len(rawFile))
	for i := uint32(0); i < totalChunks; i++ {
		start := int(i) * MaxFileChunkPayload
		end := start + MaxFileChunkPayload
		if end > len(rawFile) {
			end = len(rawFile)
		}
		pkt, err := EncodeFileDataChunk(
			signPriv, aliceBoxPub, dmKeyAlice,
			FileScopeDM, [8]byte{}, fileID,
			i, totalChunks, fileSum, rawFile[start:end],
		)
		if err != nil {
			t.Fatalf("EncodeFileDataChunk %d failed: %v", i, err)
		}
		if len(pkt) != PacketSize {
			t.Fatalf("chunk %d not constant %dB", i, PacketSize)
		}
		dec, err := DecodeFileChunk(pkt, dmKeyBob, FileScopeDM, [8]byte{})
		if err != nil {
			t.Fatalf("DecodeFileChunk %d failed: %v", i, err)
		}
		if dec.Kind != FileChunkData || dec.ChunkIndex != i || dec.FileID != fileID || dec.FileSHA256 != fileSum {
			t.Fatalf("decoded data chunk %d mismatch", i)
		}
		reassembled = append(reassembled, dec.Data...)
	}
	if !bytes.Equal(reassembled, rawFile) {
		t.Fatal("reassembled file bytes mismatch")
	}
	if sha256.Sum256(reassembled) != fileSum {
		t.Fatal("reassembled SHA-256 mismatch")
	}

	// 2. Room scope encrypted with DeriveRoomKey
	roomKey, roomTag, err := crypto.DeriveRoomKey("nearby", "storm-shelter-42")
	if err != nil {
		t.Fatal(err)
	}
	roomDataPkt, err := EncodeFileDataChunk(
		signPriv, aliceBoxPub, roomKey,
		FileScopeRoom, roomTag, fileID,
		0, 1, fileSum, rawFile[:512],
	)
	if err != nil {
		t.Fatalf("EncodeFileDataChunk Room failed: %v", err)
	}
	decRoom, err := DecodeFileChunk(roomDataPkt, roomKey, FileScopeRoom, roomTag)
	if err != nil {
		t.Fatalf("DecodeFileChunk Room failed: %v", err)
	}
	if !bytes.Equal(decRoom.Data, rawFile[:512]) {
		t.Fatal("room chunk data mismatch")
	}

	// 3. Tamper & wrong-key rejections
	wrongKey, wrongTag, _ := crypto.DeriveRoomKey("nearby", "wrong-pass")
	if _, err := DecodeFileChunk(roomDataPkt, wrongKey, FileScopeRoom, wrongTag); err == nil {
		t.Fatal("expected wrong room key/tag to fail")
	}
	// 1-bit ciphertext flip
	tamperedCipher := roomDataPkt
	tamperedCipher[80] ^= 0x01
	if _, err := DecodeFileChunk(tamperedCipher, roomKey, FileScopeRoom, roomTag); err == nil {
		t.Fatal("expected 1-bit ciphertext tamper to fail ChaCha20-Poly1305 AEAD")
	}
	// 1-bit outer header AAD flip (Nonce or BoxPub)
	tamperedAAD := roomDataPkt
	tamperedAAD[12] ^= 0x80
	if _, err := DecodeFileChunk(tamperedAAD, roomKey, FileScopeRoom, roomTag); err == nil {
		t.Fatal("expected AAD tamper to fail ChaCha20-Poly1305 AEAD")
	}
}
