package mesh

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net"
	"testing"
	"time"

	"github.com/1nc0gn30/zothnet/pkg/crypto"
	"github.com/1nc0gn30/zothnet/pkg/discovery"
	"github.com/1nc0gn30/zothnet/pkg/identity"
	"github.com/1nc0gn30/zothnet/pkg/onion"
)

func getFreePortForFileTest(t *testing.T) int {
	t.Helper()
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	port := conn.LocalAddr().(*net.UDPAddr).Port
	_ = conn.Close()
	return port
}

func TestFileDropEngineSHA256TamperRejection(t *testing.T) {
	sender, err := identity.Generate("Tamper-Sender")
	if err != nil {
		t.Fatal(err)
	}
	receiver, err := identity.Generate("Tamper-Recv")
	if err != nil {
		t.Fatal(err)
	}
	aeadKey, err := crypto.DerivePairwiseAEADKey(sender.BoxPriv, receiver.BoxPub, sender.BoxPub)
	if err != nil {
		t.Fatal(err)
	}

	fe := NewFileDropEngine(t.TempDir())

	// Craft a file whose declared FileSHA256 does NOT match the reassembled bytes!
	// Even though every individual chunk has valid AEAD + valid Ed25519 signature,
	// reassembly MUST reject it with SHA-256 tamper error and refuse GetDownload.
	payload := []byte("corrupted-or-mismatched-file-body-1234567890")
	bogusSHA := sha256.Sum256([]byte("completely-different-content"))
	var fileID [16]byte
	_, _ = rand.Read(fileID[:])

	metaPkt, err := onion.EncodeFileMetaChunk(
		sender.SignPriv, sender.BoxPub, aeadKey,
		onion.FileScopeDM, [8]byte{}, fileID,
		1, uint32(len(payload)), bogusSHA,
		sender.Alias, "", "tampered.txt", "text/plain", time.Now().UnixMilli(),
	)
	if err != nil {
		t.Fatal(err)
	}
	dataPkt, err := onion.EncodeFileDataChunk(
		sender.SignPriv, sender.BoxPub, aeadKey,
		onion.FileScopeDM, [8]byte{}, fileID,
		0, 1, bogusSHA, payload,
	)
	if err != nil {
		t.Fatal(err)
	}

	decMeta, err := onion.DecodeFileChunk(metaPkt, aeadKey, onion.FileScopeDM, [8]byte{})
	if err != nil {
		t.Fatal(err)
	}
	decData, err := onion.DecodeFileChunk(dataPkt, aeadKey, onion.FileScopeDM, [8]byte{})
	if err != nil {
		t.Fatal(err)
	}

	if completed, _, err := fe.IngestChunk(decMeta, nil); err != nil || completed {
		t.Fatalf("expected meta chunk pending, got completed=%v err=%v", completed, err)
	}
	completed, rec, err := fe.IngestChunk(decData, nil)
	if err == nil || completed {
		t.Fatalf("expected SHA-256 tamper rejection error, got completed=%v rec=%+v", completed, rec)
	}
	if rec.Status != "tampered" || rec.SHA256Verified {
		t.Fatalf("expected status=tampered & SHA256Verified=false, got %+v", rec)
	}

	// Download MUST be blocked for tampered transfer
	if _, _, dlErr := fe.GetDownload(rec.ID); dlErr == nil {
		t.Fatal("expected GetDownload to reject tampered file")
	}

	snap := fe.Snapshot("", "", "", nil)
	if snap.RejectedTransfers != 1 {
		t.Fatalf("expected RejectedTransfers=1, got %d", snap.RejectedTransfers)
	}
}

func TestEncryptedFileDropDMAndRoomOverUDP(t *testing.T) {
	portA := getFreePortForFileTest(t)
	portB := getFreePortForFileTest(t)

	idA, err := identity.Generate("Spectral-One")
	if err != nil {
		t.Fatal(err)
	}
	idB, err := identity.Generate("Cipher-Two")
	if err != nil {
		t.Fatal(err)
	}

	nodeA, err := NewNode(idA, portA)
	if err != nil {
		t.Fatal(err)
	}
	if err := nodeA.Start(); err != nil {
		t.Fatal(err)
	}
	defer nodeA.Stop()

	nodeB, err := NewNode(idB, portB)
	if err != nil {
		t.Fatal(err)
	}
	if err := nodeB.Start(); err != nil {
		t.Fatal(err)
	}
	defer nodeB.Stop()

	// Register Node B on Node A via signed presence beacon
	txtB, err := nodeB.SignedPresenceBeacon()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := nodeA.IngestNearbyPeer(discovery.NearbyInjectRequest{
		BoxPubHex:       txtB.BoxPubHex,
		SignPubHex:      txtB.SignPubHex,
		Fingerprint:     txtB.Fingerprint,
		Alias:           txtB.Alias,
		IP:              "127.0.0.1",
		Port:            portB,
		Transport:       discovery.TransportMDNS,
		BeaconVersion:   txtB.Version,
		BeaconTimestamp: txtB.Timestamp,
		BeaconNonce:     txtB.Nonce,
		BeaconSignature: txtB.Signature,
	}); err != nil {
		t.Fatal(err)
	}

	// 1. DM multi-chunk encrypted file drop (12 KiB = 12 chunks)
	dmBytes := make([]byte, 12*1024+137)
	if _, err := rand.Read(dmBytes); err != nil {
		t.Fatal(err)
	}
	wantDMSum := sha256.Sum256(dmBytes)
	wantDMHex := hex.EncodeToString(wantDMSum[:])

	sentRec, err := nodeA.SendEncryptedFile("dm", idB.NodeID(), "", "", "", "tactical-map.bin", "application/octet-stream", dmBytes)
	if err != nil {
		t.Fatalf("SendEncryptedFile DM failed: %v", err)
	}
	if sentRec.SHA256 != wantDMHex || sentRec.TotalChunks != 13 {
		t.Fatalf("unexpected sent DM record: %+v", sentRec)
	}

	// Wait for Node B to receive, reassemble, and SHA-256 verify all 13 chunks
	deadline := time.Now().Add(4 * time.Second)
	var gotDM bool
	for time.Now().Before(deadline) {
		rec, blob, err := nodeB.FileDrops().GetDownload(sentRec.ID)
		if err == nil && rec.Status == "verified" && rec.SHA256Verified && bytes.Equal(blob, dmBytes) {
			gotDM = true
			break
		}
		time.Sleep(40 * time.Millisecond)
	}
	if !gotDM {
		t.Fatalf("Node B did not complete SHA-256 verified DM file drop %s", sentRec.ID)
	}

	// 2. Room encrypted file drop with custom passphrase sealed with DeriveRoomKey
	nodeA.Room().Configure("field-ops", "ember-key-77")
	nodeB.Room().Configure("field-ops", "ember-key-77")

	roomBytes := []byte("Sovereign mesh frequency plan: UDP 42069, Multicast 239.42.69.1, ChaCha20-Poly1305 AEAD.\n")
	roomRec, err := nodeA.SendEncryptedFile("room", "", "", "field-ops", "ember-key-77", "freq-plan.txt", "text/plain", roomBytes)
	if err != nil {
		t.Fatalf("SendEncryptedFile Room failed: %v", err)
	}

	var gotRoom bool
	deadline = time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		rec, blob, err := nodeB.FileDrops().GetDownload(roomRec.ID)
		if err == nil && rec.Scope == "room" && rec.Room == "field-ops" && rec.SHA256Verified && bytes.Equal(blob, roomBytes) {
			gotRoom = true
			break
		}
		time.Sleep(40 * time.Millisecond)
	}
	if !gotRoom {
		t.Fatalf("Node B did not receive verified Room file drop %s", roomRec.ID)
	}

	// 3. Oversized (> 4 MiB) file must be rejected cleanly
	oversized := make([]byte, onion.MaxFileDropBytes+1)
	if _, err := nodeA.SendEncryptedFile("dm", idB.NodeID(), "", "", "", "huge.bin", "application/octet-stream", oversized); err == nil {
		t.Fatal("expected > 4 MiB file drop to be rejected")
	}
}
