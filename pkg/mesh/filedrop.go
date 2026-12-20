package mesh

import (
	"bytes"
	crand "crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sort"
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
	maxStoredFileDrops = 48
	pendingFileTTL     = 10 * time.Minute
)

// FileDropRecord describes an encrypted P2P or Nearby Room file transfer.
type FileDropRecord struct {
	ID             string `json:"id"`
	Scope          string `json:"scope"` // "dm" or "room"
	Room           string `json:"room,omitempty"`
	PeerID         string `json:"peer_id,omitempty"` // DM counterparty node_id
	SenderID       string `json:"sender_id"`
	SenderShortID  string `json:"sender_short_id"`
	SenderAlias    string `json:"sender_alias"`
	SignPubHex     string `json:"sign_pub_hex"`
	FileName       string `json:"file_name"`
	MimeType       string `json:"mime_type"`
	Size           int    `json:"size"`
	SHA256         string `json:"sha256"`
	SHA256Short    string `json:"sha256_short"`
	Dir            string `json:"dir"`    // "in" or "out"
	Status         string `json:"status"` // "receiving", "verified", "sent", "tampered"
	ChunksReceived int    `json:"chunks_received"`
	TotalChunks    int    `json:"total_chunks"`
	ProgressPct    int    `json:"progress_pct"`
	Cipher         string `json:"cipher"`
	AEADVerified   bool   `json:"aead_verified"`
	SigVerified    bool   `json:"sig_verified"`
	SHA256Verified bool   `json:"sha256_verified"`
	Trusted        bool   `json:"trusted"`
	Timestamp      int64  `json:"timestamp"`
	TargetsSent    int    `json:"targets_sent,omitempty"`
	Error          string `json:"error,omitempty"`
}

// FileDropSnapshot summarizes encrypted file drops and verification counters.
type FileDropSnapshot struct {
	Files             []FileDropRecord `json:"files"`
	Count             int              `json:"count"`
	MaxBytes          int              `json:"max_bytes"`
	VerifiedReceived  uint64           `json:"verified_received"`
	RejectedChunks    uint64           `json:"rejected_chunks"`
	RejectedTransfers uint64           `json:"rejected_transfers"`
}

type pendingFileTransfer struct {
	fileID      [16]byte
	scope       byte
	boxPub      [32]byte
	signPub     [32]byte
	fileSHA256  [32]byte
	totalChunks uint32
	totalSize   uint32
	hasMeta     bool
	alias       string
	room        string
	fileName    string
	mimeType    string
	timestamp   int64
	chunks      map[uint32][]byte
	updatedAt   time.Time
}

// FileDropEngine handles chunked ChaCha20-Poly1305 AEAD + Ed25519 encrypted file drops,
// out-of-order reassembly, strict SHA-256 verification, and bounded persistence.
type FileDropEngine struct {
	mu                sync.RWMutex
	storageDir        string
	records           map[string]FileDropRecord
	order             []string
	blobs             map[string][]byte
	pending           map[string]*pendingFileTransfer
	verifiedReceived  uint64
	rejectedChunks    uint64
	rejectedTransfers uint64
}

// NewFileDropEngine creates a FileDropEngine optionally backed by storageDir on disk.
func NewFileDropEngine(storageDir string) *FileDropEngine {
	fe := &FileDropEngine{
		storageDir: storageDir,
		records:    make(map[string]FileDropRecord),
		order:      make([]string, 0, 16),
		blobs:      make(map[string][]byte),
		pending:    make(map[string]*pendingFileTransfer),
	}
	if storageDir != "" {
		fe.loadFromDisk()
	}
	return fe
}

func sanitizeDropFileName(name string) string {
	clean := filepath.Base(strings.TrimSpace(name))
	if clean == "" || clean == "." || clean == "/" || clean == string(filepath.Separator) {
		return "mesh-drop.bin"
	}
	var b strings.Builder
	for _, r := range clean {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') ||
			r == '.' || r == '-' || r == '_' || r == ' ' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
		if b.Len() >= 120 {
			break
		}
	}
	out := strings.TrimSpace(b.String())
	if out == "" {
		return "mesh-drop.bin"
	}
	return out
}

func scopeLabel(scope byte) string {
	if scope == onion.FileScopeRoom {
		return "room"
	}
	return "dm"
}

func shortNodeIDFromHex(boxHex string) string {
	if len(boxHex) < 12 {
		return "zoth:" + boxHex
	}
	return "zoth:" + boxHex[:6] + ".." + boxHex[len(boxHex)-4:]
}

// RecordRejection increments the rejected encrypted chunk counter.
func (fe *FileDropEngine) RecordRejection() {
	fe.mu.Lock()
	fe.rejectedChunks++
	fe.mu.Unlock()
}

// RecordOutbound stores a locally verified copy of an outbound encrypted file drop.
func (fe *FileDropEngine) RecordOutbound(rec FileDropRecord, data []byte) FileDropRecord {
	fe.mu.Lock()
	defer fe.mu.Unlock()

	cp := make([]byte, len(data))
	copy(cp, data)
	fe.upsertRecordLocked(rec, cp)
	fe.saveIndexLocked()
	return rec
}

// IngestChunk ingests a single AEAD-decrypted and Ed25519-verified TypeFileChunk frame,
// reassembling the file once metadata and all chunks arrive and strictly verifying SHA-256.
func (fe *FileDropEngine) IngestChunk(chunk *onion.FileChunkPayload, isTrusted func(string) bool) (completed bool, rec FileDropRecord, err error) {
	if chunk == nil {
		return false, FileDropRecord{}, errors.New("nil file chunk")
	}
	if chunk.TotalChunks == 0 || chunk.TotalChunks > onion.MaxFileDropChunks {
		fe.RecordRejection()
		return false, FileDropRecord{}, errors.New("chunk count out of bounds")
	}

	idHex := hex.EncodeToString(chunk.FileID[:])
	recID := "fd_" + idHex
	boxHex := hex.EncodeToString(chunk.BoxPub[:])
	signHex := hex.EncodeToString(chunk.SignPub[:])
	shaHex := hex.EncodeToString(chunk.FileSHA256[:])
	shaShort := shaHex[:12]

	fe.mu.Lock()
	defer fe.mu.Unlock()

	now := time.Now()
	fe.purgeStalePendingLocked(now)

	// Ignore late duplicate chunks for an already finalized transfer
	if existing, done := fe.records[recID]; done && (existing.Status == "verified" || existing.Status == "sent") {
		return false, existing, nil
	}

	pt, exists := fe.pending[idHex]
	if !exists {
		pt = &pendingFileTransfer{
			fileID:      chunk.FileID,
			scope:       chunk.Scope,
			boxPub:      chunk.BoxPub,
			signPub:     chunk.SignPub,
			fileSHA256:  chunk.FileSHA256,
			totalChunks: chunk.TotalChunks,
			timestamp:   now.UnixMilli(),
			chunks:      make(map[uint32][]byte, minUint32(chunk.TotalChunks, 64)),
			updatedAt:   now,
		}
		fe.pending[idHex] = pt
	} else {
		// Enforce cryptographic identity & manifest consistency across every chunk!
		if pt.scope != chunk.Scope || pt.boxPub != chunk.BoxPub || pt.signPub != chunk.SignPub ||
			pt.fileSHA256 != chunk.FileSHA256 || pt.totalChunks != chunk.TotalChunks {
			fe.rejectedChunks++
			return false, FileDropRecord{}, errors.New("inconsistent sender identity or SHA-256 across file chunks")
		}
		pt.updatedAt = now
	}

	switch chunk.Kind {
	case onion.FileChunkMeta:
		if chunk.TotalSize == 0 || chunk.TotalSize > onion.MaxFileDropBytes {
			fe.rejectedChunks++
			return false, FileDropRecord{}, errors.New("invalid file drop size")
		}
		pt.hasMeta = true
		pt.totalSize = chunk.TotalSize
		pt.alias = strings.TrimSpace(chunk.Alias)
		pt.room = sanitizeRoomName(chunk.Room)
		pt.fileName = sanitizeDropFileName(chunk.FileName)
		pt.mimeType = strings.TrimSpace(chunk.MimeType)
		if pt.mimeType == "" {
			pt.mimeType = "application/octet-stream"
		}
		if chunk.Timestamp > 0 {
			pt.timestamp = chunk.Timestamp
		}
	case onion.FileChunkData:
		if chunk.ChunkIndex >= pt.totalChunks {
			fe.rejectedChunks++
			return false, FileDropRecord{}, errors.New("chunk index out of bounds")
		}
		if _, dup := pt.chunks[chunk.ChunkIndex]; !dup {
			sliceCopy := make([]byte, len(chunk.Data))
			copy(sliceCopy, chunk.Data)
			pt.chunks[chunk.ChunkIndex] = sliceCopy
		}
	default:
		fe.rejectedChunks++
		return false, FileDropRecord{}, errors.New("unknown chunk kind")
	}

	alias := pt.alias
	if alias == "" || identity.IsHardwareLeakingAlias(alias) {
		alias = "Peer-" + strings.ToUpper(boxHex[:6])
	}
	fileName := pt.fileName
	if fileName == "" {
		fileName = "incoming-" + idHex[:8] + ".bin"
	}
	mimeType := pt.mimeType
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	trusted := isTrusted != nil && isTrusted(boxHex)
	receivedCount := len(pt.chunks)
	pct := 0
	if pt.totalChunks > 0 {
		pct = (receivedCount * 100) / int(pt.totalChunks)
		if pct > 99 && (!pt.hasMeta || uint32(receivedCount) < pt.totalChunks) {
			pct = 99
		}
	}

	peerID := "zoth:" + boxHex
	rec = FileDropRecord{
		ID:             recID,
		Scope:          scopeLabel(pt.scope),
		Room:           "",
		PeerID:         peerID,
		SenderID:       peerID,
		SenderShortID:  shortNodeIDFromHex(boxHex),
		SenderAlias:    alias,
		SignPubHex:     signHex,
		FileName:       fileName,
		MimeType:       mimeType,
		Size:           int(pt.totalSize),
		SHA256:         shaHex,
		SHA256Short:    shaShort,
		Dir:            "in",
		Status:         "receiving",
		ChunksReceived: receivedCount,
		TotalChunks:    int(pt.totalChunks),
		ProgressPct:    pct,
		Cipher:         "ChaCha20-Poly1305-AEAD + Ed25519",
		AEADVerified:   true,
		SigVerified:    true,
		SHA256Verified: false,
		Trusted:        trusted,
		Timestamp:      pt.timestamp,
	}
	if pt.scope == onion.FileScopeRoom {
		rec.Room = pt.room
	}

	// Still waiting for metadata or remaining chunks
	if !pt.hasMeta || uint32(receivedCount) < pt.totalChunks {
		fe.upsertRecordLocked(rec, nil)
		return false, rec, nil
	}

	// All chunks + metadata received -> reassemble & strictly verify SHA-256!
	assembled := make([]byte, 0, pt.totalSize)
	for i := uint32(0); i < pt.totalChunks; i++ {
		part, ok := pt.chunks[i]
		if !ok {
			fe.upsertRecordLocked(rec, nil)
			return false, rec, nil
		}
		assembled = append(assembled, part...)
	}

	delete(fe.pending, idHex)

	actualSum := sha256.Sum256(assembled)
	if len(assembled) != int(pt.totalSize) || actualSum != pt.fileSHA256 {
		rec.Status = "tampered"
		rec.SHA256Verified = false
		rec.ProgressPct = 100
		rec.Error = fmt.Sprintf("SHA-256 verification failed (expected %s, got %s)", shaShort, hex.EncodeToString(actualSum[:6]))
		fe.rejectedTransfers++
		fe.upsertRecordLocked(rec, nil)
		fe.saveIndexLocked()
		return false, rec, errors.New(rec.Error)
	}

	rec.Status = "verified"
	rec.SHA256Verified = true
	rec.ProgressPct = 100
	rec.Size = len(assembled)
	fe.verifiedReceived++
	fe.upsertRecordLocked(rec, assembled)
	fe.saveIndexLocked()
	return true, rec, nil
}

// Snapshot lists file drop records optionally filtered by scope ("dm"|"room"), peerID, or room.
func (fe *FileDropEngine) Snapshot(scope, peerID, room string, isTrusted func(string) bool) FileDropSnapshot {
	fe.mu.RLock()
	defer fe.mu.RUnlock()

	cleanPeer := ""
	if strings.TrimSpace(peerID) != "" {
		cleanPeer = identity.CleanNodeID(peerID)
	}
	cleanRoom := ""
	if strings.TrimSpace(room) != "" {
		cleanRoom = sanitizeRoomName(room)
	}
	cleanScope := strings.ToLower(strings.TrimSpace(scope))

	out := make([]FileDropRecord, 0, len(fe.order))
	for _, id := range fe.order {
		r, ok := fe.records[id]
		if !ok {
			continue
		}
		if cleanScope != "" && r.Scope != cleanScope {
			continue
		}
		if cleanPeer != "" && identity.CleanNodeID(r.PeerID) != cleanPeer && identity.CleanNodeID(r.SenderID) != cleanPeer {
			continue
		}
		if cleanRoom != "" && r.Room != cleanRoom {
			continue
		}
		cp := r
		if isTrusted != nil && cp.SenderID != "" {
			if isTrusted(identity.CleanNodeID(cp.SenderID)) {
				cp.Trusted = true
			}
		}
		out = append(out, cp)
	}

	sort.Slice(out, func(i, j int) bool {
		return out[i].Timestamp > out[j].Timestamp
	})

	return FileDropSnapshot{
		Files:             out,
		Count:             len(out),
		MaxBytes:          onion.MaxFileDropBytes,
		VerifiedReceived:  fe.verifiedReceived,
		RejectedChunks:    fe.rejectedChunks,
		RejectedTransfers: fe.rejectedTransfers,
	}
}

// GetDownload retrieves verified file metadata and bytes for a completed transfer ID.
func (fe *FileDropEngine) GetDownload(id string) (FileDropRecord, []byte, error) {
	cleanID := strings.TrimSpace(id)
	if cleanID == "" {
		return FileDropRecord{}, nil, errors.New("missing file id")
	}

	fe.mu.RLock()
	rec, ok := fe.records[cleanID]
	blob, hasBlob := fe.blobs[cleanID]
	dir := fe.storageDir
	fe.mu.RUnlock()

	if !ok {
		return FileDropRecord{}, nil, os.ErrNotExist
	}
	if !rec.SHA256Verified || rec.Status == "tampered" || rec.Status == "receiving" {
		return rec, nil, errors.New("file transfer is not SHA-256 verified yet")
	}
	if !hasBlob && dir != "" {
		diskBytes, err := os.ReadFile(filepath.Join(dir, sanitizeDropFileName(cleanID)+".blob"))
		if err != nil {
			return rec, nil, os.ErrNotExist
		}
		blob = diskBytes
	}
	if len(blob) == 0 {
		return rec, nil, os.ErrNotExist
	}
	// Re-verify digest on read to defend against local storage corruption
	sum := sha256.Sum256(blob)
	if hex.EncodeToString(sum[:]) != rec.SHA256 {
		return rec, nil, errors.New("stored file failed SHA-256 integrity verification")
	}
	cp := make([]byte, len(blob))
	copy(cp, blob)
	return rec, cp, nil
}

func (fe *FileDropEngine) upsertRecordLocked(rec FileDropRecord, blob []byte) {
	if _, exists := fe.records[rec.ID]; !exists {
		fe.order = append(fe.order, rec.ID)
	}
	fe.records[rec.ID] = rec
	if blob != nil {
		fe.blobs[rec.ID] = blob
		if fe.storageDir != "" {
			_ = os.MkdirAll(fe.storageDir, 0700)
			blobPath := filepath.Join(fe.storageDir, sanitizeDropFileName(rec.ID)+".blob")
			tmp := blobPath + ".tmp"
			if err := os.WriteFile(tmp, blob, 0600); err == nil {
				_ = os.Rename(tmp, blobPath)
			}
		}
	}
	// Evict oldest records when exceeding maxStoredFileDrops
	for len(fe.order) > maxStoredFileDrops {
		evictID := fe.order[0]
		fe.order = fe.order[1:]
		delete(fe.records, evictID)
		delete(fe.blobs, evictID)
		if fe.storageDir != "" {
			_ = os.Remove(filepath.Join(fe.storageDir, sanitizeDropFileName(evictID)+".blob"))
		}
	}
}

func (fe *FileDropEngine) purgeStalePendingLocked(now time.Time) {
	for id, pt := range fe.pending {
		if now.Sub(pt.updatedAt) > pendingFileTTL {
			delete(fe.pending, id)
		}
	}
}

func (fe *FileDropEngine) loadFromDisk() {
	idxPath := filepath.Join(fe.storageDir, "filedrops_index.json")
	data, err := os.ReadFile(idxPath)
	if err != nil || len(data) == 0 {
		return
	}
	var list []FileDropRecord
	if err := json.Unmarshal(data, &list); err != nil {
		return
	}
	fe.mu.Lock()
	defer fe.mu.Unlock()
	for _, r := range list {
		if r.ID == "" {
			continue
		}
		fe.records[r.ID] = r
		fe.order = append(fe.order, r.ID)
	}
}

func (fe *FileDropEngine) saveIndexLocked() {
	if fe.storageDir == "" {
		return
	}
	list := make([]FileDropRecord, 0, len(fe.order))
	for _, id := range fe.order {
		if r, ok := fe.records[id]; ok {
			list = append(list, r)
		}
	}
	data, err := json.Marshal(list)
	if err != nil {
		return
	}
	_ = os.MkdirAll(fe.storageDir, 0700)
	idxPath := filepath.Join(fe.storageDir, "filedrops_index.json")
	tmp := idxPath + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err == nil {
		_ = os.Rename(tmp, idxPath)
	}
}

func minUint32(a, b uint32) uint32 {
	if a < b {
		return a
	}
	return b
}

// FileDrops returns the node's encrypted P2P/Room FileDropEngine.
func (n *Node) FileDrops() *FileDropEngine {
	return n.fileDrops
}

// GetFileDropsSnapshot returns the list of encrypted file drops and counters.
func (n *Node) GetFileDropsSnapshot(scope, peerID, room string) FileDropSnapshot {
	if n.fileDrops == nil {
		return FileDropSnapshot{Files: []FileDropRecord{}, MaxBytes: onion.MaxFileDropBytes}
	}
	return n.fileDrops.Snapshot(scope, peerID, room, func(boxPubHex string) bool {
		return n.nearby != nil && n.nearby.IsTrusted(boxPubHex)
	})
}

// SendEncryptedFile chunks a file (up to 4 MiB), signs every metadata & data chunk
// with Ed25519, seals each chunk with ChaCha20-Poly1305 AEAD inside constant 1,280B
// TypeFileChunk (0x0B) wire frames, and transmits it either to a DM peer or the active
// Nearby Encrypted Mesh Room.
func (n *Node) SendEncryptedFile(
	scope string,
	peerID string,
	endpoint string,
	room string,
	passphrase string,
	fileName string,
	mimeType string,
	data []byte,
) (FileDropRecord, error) {
	if n.ID == nil || n.fileDrops == nil {
		return FileDropRecord{}, errors.New("file drop engine unavailable")
	}
	if n.conn == nil {
		return FileDropRecord{}, errors.New("node UDP socket not active")
	}
	if len(data) == 0 {
		return FileDropRecord{}, errors.New("file cannot be empty")
	}
	if len(data) > onion.MaxFileDropBytes {
		return FileDropRecord{}, fmt.Errorf("file size %d exceeds 4 MiB limit (%d bytes)", len(data), onion.MaxFileDropBytes)
	}

	cleanScope := strings.ToLower(strings.TrimSpace(scope))
	if cleanScope == "" {
		if strings.TrimSpace(peerID) != "" {
			cleanScope = "dm"
		} else {
			cleanScope = "room"
		}
	}
	if cleanScope != "dm" && cleanScope != "room" {
		return FileDropRecord{}, errors.New("scope must be 'dm' or 'room'")
	}

	cleanName := sanitizeDropFileName(fileName)
	cleanMime := strings.TrimSpace(mimeType)
	if cleanMime == "" {
		cleanMime = "application/octet-stream"
	}

	fileSum := sha256.Sum256(data)
	shaHex := hex.EncodeToString(fileSum[:])

	var fileID [16]byte
	if _, err := io.ReadFull(crand.Reader, fileID[:]); err != nil {
		return FileDropRecord{}, fmt.Errorf("failed to generate file drop id: %w", err)
	}

	totalChunks := uint32((len(data) + onion.MaxFileChunkPayload - 1) / onion.MaxFileChunkPayload)
	tsMs := time.Now().UnixMilli()

	var (
		wireScope   byte
		aeadKey     [32]byte
		roomTag     [8]byte
		targetRoom  string
		targetPeer  string
		dmAddr      *net.UDPAddr
		targetsSent int
	)

	if cleanScope == "room" {
		if n.room == nil {
			return FileDropRecord{}, errors.New("room engine unavailable")
		}
		activeRoom, activePass, rk, rt := n.room.ActiveConfig()
		targetRoom = activeRoom
		targetPass := activePass
		if strings.TrimSpace(room) != "" {
			targetRoom = sanitizeRoomName(room)
		}
		if passphrase != "" {
			targetPass = strings.TrimSpace(passphrase)
		}
		if targetRoom != activeRoom || targetPass != activePass {
			n.room.Configure(targetRoom, targetPass)
			_, _, rk, rt = n.room.ActiveConfig()
		}
		wireScope = onion.FileScopeRoom
		aeadKey = rk
		roomTag = rt
	} else {
		wireScope = onion.FileScopeDM
		resolvedAddr, resolvedKey, resolvedPeerHex, err := n.resolveDMFileTarget(peerID, endpoint)
		if err != nil {
			return FileDropRecord{}, err
		}
		dmAddr = resolvedAddr
		aeadKey = resolvedKey
		targetPeer = "zoth:" + resolvedPeerHex
	}

	// Build & transmit signed metadata manifest frame first
	metaPkt, err := onion.EncodeFileMetaChunk(
		n.ID.SignPriv, n.ID.BoxPub, aeadKey,
		wireScope, roomTag, fileID,
		totalChunks, uint32(len(data)), fileSum,
		n.ID.GetAlias(), targetRoom, cleanName, cleanMime, tsMs,
	)
	if err != nil {
		return FileDropRecord{}, err
	}

	sendFrame := func(pkt onion.RawPacket) (int, error) {
		if wireScope == onion.FileScopeRoom {
			return n.dispatchRoomFrame(pkt), nil
		}
		if _, err := n.conn.WriteToUDP(pkt[:], dmAddr); err != nil {
			return 0, fmt.Errorf("udp file chunk transmit failed: %w", err)
		}
		atomic.AddUint64(&n.Stats.PacketsSent, 1)
		atomic.AddUint64(&n.Stats.BytesSent, onion.PacketSize)
		return 1, nil
	}

	sent, err := sendFrame(metaPkt)
	if err != nil {
		return FileDropRecord{}, err
	}
	targetsSent = sent

	// Transmit every 1 KiB chunk as a constant 1,280B ChaCha20-Poly1305 + Ed25519 wire frame
	for idx := uint32(0); idx < totalChunks; idx++ {
		start := int(idx) * onion.MaxFileChunkPayload
		end := start + onion.MaxFileChunkPayload
		if end > len(data) {
			end = len(data)
		}
		chunkPkt, err := onion.EncodeFileDataChunk(
			n.ID.SignPriv, n.ID.BoxPub, aeadKey,
			wireScope, roomTag, fileID,
			idx, totalChunks, fileSum, data[start:end],
		)
		if err != nil {
			return FileDropRecord{}, err
		}
		if _, err := sendFrame(chunkPkt); err != nil {
			return FileDropRecord{}, err
		}
		// Gentle pacing every 24 frames to prevent UDP socket buffer drops on multi-MB drops
		if (idx+1)%24 == 0 {
			time.Sleep(1 * time.Millisecond)
		}
	}

	rec := FileDropRecord{
		ID:             "fd_" + hex.EncodeToString(fileID[:]),
		Scope:          cleanScope,
		Room:           targetRoom,
		PeerID:         targetPeer,
		SenderID:       n.ID.NodeID(),
		SenderShortID:  n.ID.ShortID(),
		SenderAlias:    n.ID.GetAlias(),
		SignPubHex:     n.ID.SignPubHex,
		FileName:       cleanName,
		MimeType:       cleanMime,
		Size:           len(data),
		SHA256:         shaHex,
		SHA256Short:    shaHex[:12],
		Dir:            "out",
		Status:         "sent",
		ChunksReceived: int(totalChunks),
		TotalChunks:    int(totalChunks),
		ProgressPct:    100,
		Cipher:         "ChaCha20-Poly1305-AEAD + Ed25519",
		AEADVerified:   true,
		SigVerified:    true,
		SHA256Verified: true,
		Trusted:        true,
		Timestamp:      tsMs,
		TargetsSent:    targetsSent,
	}

	return n.fileDrops.RecordOutbound(rec, data), nil
}

func (n *Node) resolveDMFileTarget(peerID, endpoint string) (*net.UDPAddr, [32]byte, string, error) {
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
		if len(cleanHex) != 64 {
			cleanHex = peer.BoxPubHex
		}
		if targetEndpoint == "" {
			targetEndpoint = peer.Endpoint
		}
	}
	if len(cleanHex) != 64 {
		return nil, [32]byte{}, "", errors.New("peer has no verified X25519 public key; connect first")
	}
	pubBytes, err := hex.DecodeString(cleanHex)
	if err != nil || len(pubBytes) != 32 {
		return nil, [32]byte{}, "", errors.New("invalid peer X25519 public key")
	}
	var destPub [32]byte
	copy(destPub[:], pubBytes)

	n.peersMu.RLock()
	sess, exists := n.peers[cleanHex]
	var remoteAddr *net.UDPAddr
	var aeadKey [32]byte
	if exists && sess.RemoteAddr != nil {
		addrCopy := *sess.RemoteAddr
		remoteAddr = &addrCopy
		aeadKey = sess.ActiveAEADKey()
	}
	n.peersMu.RUnlock()

	if remoteAddr == nil {
		if targetEndpoint == "" {
			return nil, [32]byte{}, "", errors.New("peer has no reachable UDP endpoint")
		}
		resolved, err := net.ResolveUDPAddr("udp4", targetEndpoint)
		if err != nil {
			return nil, [32]byte{}, "", fmt.Errorf("invalid peer endpoint: %w", err)
		}
		derived, err := crypto.DerivePairwiseAEADKey(n.ID.BoxPriv, destPub, n.ID.BoxPub)
		if err != nil {
			return nil, [32]byte{}, "", err
		}
		remoteAddr = resolved
		aeadKey = derived
	}
	return remoteAddr, aeadKey, cleanHex, nil
}

func (n *Node) handleFileChunk(frame onion.RawPacket, remoteAddr *net.UDPAddr) {
	if n.fileDrops == nil || n.ID == nil {
		return
	}
	scope, senderBoxPub, _, err := onion.PeekFileChunkHeader(frame)
	if err != nil {
		n.fileDrops.RecordRejection()
		return
	}
	// Ignore our own echoed broadcast/multicast frames
	if bytes.Equal(senderBoxPub[:], n.ID.BoxPub[:]) {
		return
	}

	var decoded *onion.FileChunkPayload

	if scope == onion.FileScopeRoom {
		if n.room == nil {
			return
		}
		activeRoom, _, roomKey, roomTag := n.room.ActiveConfig()
		p, decErr := onion.DecodeFileChunk(frame, roomKey, onion.FileScopeRoom, roomTag)
		if decErr != nil && activeRoom != defaultNearbyRoomName {
			defKey, defTag, _ := crypto.DeriveRoomKey(defaultNearbyRoomName, crypto.DefaultNearbyRoomPassphrase)
			if p2, err2 := onion.DecodeFileChunk(frame, defKey, onion.FileScopeRoom, defTag); err2 == nil {
				p = p2
				decErr = nil
			}
		}
		if decErr != nil {
			n.fileDrops.RecordRejection()
			return
		}
		decoded = p
	} else {
		senderHex := hex.EncodeToString(senderBoxPub[:])
		n.peersMu.RLock()
		session, exists := n.peers[senderHex]
		var candidateKeys [][32]byte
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
		}
		n.peersMu.RUnlock()

		if !exists {
			if derived, keyErr := crypto.DerivePairwiseAEADKey(n.ID.BoxPriv, senderBoxPub, n.ID.BoxPub); keyErr == nil {
				candidateKeys = append(candidateKeys, derived)
			}
		}

		for _, key := range candidateKeys {
			if p, decErr := onion.DecodeFileChunk(frame, key, onion.FileScopeDM, [8]byte{}); decErr == nil {
				decoded = p
				break
			}
		}
		if decoded == nil {
			n.fileDrops.RecordRejection()
			return
		}
	}

	_, rec, ingErr := n.fileDrops.IngestChunk(decoded, func(boxPubHex string) bool {
		return n.nearby != nil && n.nearby.IsTrusted(boxPubHex)
	})
	if ingErr != nil {
		return
	}

	// Surface verified sender in Nearby Radar if remoteAddr is known
	if n.nearby != nil && remoteAddr != nil && remoteAddr.IP != nil && decoded.Kind == onion.FileChunkMeta {
		boxHex := hex.EncodeToString(decoded.BoxPub[:])
		signHex := hex.EncodeToString(decoded.SignPub[:])
		_, _ = n.nearby.Ingest(discovery.NearbyInjectRequest{
			PeerID:      "zoth:" + boxHex,
			BoxPubHex:   boxHex,
			SignPubHex:  signHex,
			Fingerprint: discovery.FingerprintFromBoxPubHex(boxHex),
			Alias:       rec.SenderAlias,
			IP:          remoteAddr.IP.String(),
			Port:        remoteAddr.Port,
			Transport:   discovery.TransportLanUDP,
			PreVerified: true,
		})
	}
}

// PinPeerTrust pins a discovered/connected peer in the persistent local Trust Store.
func (n *Node) PinPeerTrust(peerID string) (*discovery.TrustedPeer, error) {
	if n == nil || n.ID == nil || n.nearby == nil {
		return nil, errors.New("node unavailable")
	}
	cleanHex := identity.CleanNodeID(peerID)
	var np *discovery.NearbyPeer
	if found, ok := n.nearby.Get(peerID); ok {
		np = found
		if len(cleanHex) != 64 && len(found.BoxPubHex) == 64 {
			cleanHex = found.BoxPubHex
		}
	}
	if len(cleanHex) != 64 {
		return nil, errors.New("peer has no verified X25519 key to pin")
	}

	alias := "Peer-" + strings.ToUpper(cleanHex[:6])
	signHex := ""
	endpoint := ""
	if np != nil {
		if np.Alias != "" {
			alias = np.Alias
		}
		signHex = np.SignPubHex
		endpoint = np.Endpoint
	}
	n.peersMu.RLock()
	if sess, ok := n.peers[cleanHex]; ok {
		if sess.Alias != "" {
			alias = sess.Alias
		}
		if signHex == "" && !bytes.Equal(sess.SignPub[:], make([]byte, 32)) {
			signHex = hex.EncodeToString(sess.SignPub[:])
		}
		if endpoint == "" && sess.RemoteAddr != nil {
			endpoint = sess.RemoteAddr.String()
		}
	}
	n.peersMu.RUnlock()

	fp := discovery.FingerprintFromBoxPubHex(cleanHex)
	sas := identity.SafetyNumberForKeys(signHex, cleanHex)
	pairwiseSAS := identity.PairwiseSafetyNumber(n.ID.SignPubHex, n.ID.BoxPubHex, signHex, cleanHex)

	pinned := n.nearby.PinTrustedPeer(discovery.TrustedPeer{
		PeerID:               "zoth:" + cleanHex,
		ShortID:              shortNodeIDFromHex(cleanHex),
		BoxPubHex:            cleanHex,
		SignPubHex:           signHex,
		Alias:                alias,
		Endpoint:             endpoint,
		Fingerprint:          fp,
		SafetyNumber:         sas,
		PairwiseSafetyNumber: pairwiseSAS,
		PinnedAt:             time.Now().UTC(),
		VerifiedBy:           "manual_radar_trust_pin",
	})
	return &pinned, nil
}
