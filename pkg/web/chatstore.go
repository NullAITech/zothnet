package web

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/1nc0gn30/zothnet/pkg/identity"
)

const (
	snippetWirePrefix = "[[ZOTH_SNIPPET:"
	snippetWireSuffix = "]]\n"
	maxMessagesPerPeer = 200
	maxThreadsStored   = 100
)

// ChatMessage is a persisted AEAD-encrypted peer-to-peer message or snippet drop.
type ChatMessage struct {
	ID           string `json:"id"`
	PeerID       string `json:"peer_id"`
	Dir          string `json:"dir"` // "in" or "out"
	Kind         string `json:"kind"` // "text" or "snippet"
	Label        string `json:"label,omitempty"`
	Content      string `json:"content"`
	Cipher       string `json:"cipher"`
	KeyExchange  string `json:"key_exchange,omitempty"`
	AEADVerified bool   `json:"aead_verified"`
	Delivered    bool   `json:"delivered"`
	Timestamp    int64  `json:"timestamp"`
}

// ChatThread holds the persistent conversation history and unread state for one peer.
type ChatThread struct {
	PeerID        string        `json:"peer_id"`
	ShortID       string        `json:"short_id"`
	Alias         string        `json:"alias"`
	Endpoint      string        `json:"endpoint,omitempty"`
	SafetyNumber  string        `json:"safety_number,omitempty"`
	Unread        int           `json:"unread"`
	LastMessage   string        `json:"last_message"`
	LastKind      string        `json:"last_kind"`
	LastTimestamp int64         `json:"last_timestamp"`
	Messages      []ChatMessage `json:"messages"`
}

// ChatStore persists per-peer encrypted chat threads cleanly on local disk.
type ChatStore struct {
	mu       sync.RWMutex
	filePath string
	threads  map[string]*ChatThread
}

// NewChatStore creates a ChatStore and loads any persisted thread history from filePath.
func NewChatStore(filePath string) *ChatStore {
	cs := &ChatStore{
		filePath: filePath,
		threads:  make(map[string]*ChatThread),
	}
	if filePath != "" {
		cs.loadFromDisk()
	}
	return cs
}

// EncodeSnippetPayload wraps a clipboard/config snippet so receiving ZothNet nodes
// render it as a structured Encrypted Drop card with 1-tap copy.
func EncodeSnippetPayload(label, body string) string {
	cleanLabel := strings.TrimSpace(label)
	cleanLabel = strings.ReplaceAll(cleanLabel, "]", "")
	cleanLabel = strings.ReplaceAll(cleanLabel, "\n", " ")
	if cleanLabel == "" {
		cleanLabel = "Encrypted Drop"
	}
	if len(cleanLabel) > 48 {
		cleanLabel = cleanLabel[:48]
	}
	return snippetWirePrefix + cleanLabel + snippetWireSuffix + body
}

// DecodeWirePayload extracts structured snippet drops if present, otherwise returns text.
func DecodeWirePayload(raw string) (kind string, label string, content string) {
	if strings.HasPrefix(raw, snippetWirePrefix) {
		rest := strings.TrimPrefix(raw, snippetWirePrefix)
		if idx := strings.Index(rest, snippetWireSuffix); idx != -1 {
			lbl := strings.TrimSpace(rest[:idx])
			if lbl == "" {
				lbl = "Encrypted Drop"
			}
			return "snippet", lbl, rest[idx+len(snippetWireSuffix):]
		}
	}
	return "text", "", raw
}

func normalizePeerKey(peerID string) string {
	clean := identity.CleanNodeID(peerID)
	if len(clean) == 64 {
		return "zoth:" + clean
	}
	trimmed := strings.TrimSpace(peerID)
	if trimmed == "" {
		return "zoth:unknown"
	}
	return trimmed
}

func shortPeerID(peerID string) string {
	clean := identity.CleanNodeID(peerID)
	if len(clean) >= 12 {
		return "zoth:" + clean[:6] + ".." + clean[len(clean)-4:]
	}
	return peerID
}

func newMessageID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return "msg_" + hex.EncodeToString(b[:])
}

// Record stores an incoming or outgoing AEAD-verified message into the peer's thread.
func (cs *ChatStore) Record(peerID, alias, endpoint, safetyNumber, dir, kind, label, content, cipher, keyExchange string, delivered bool, ts time.Time) (ChatMessage, ChatThread) {
	key := normalizePeerKey(peerID)
	if ts.IsZero() {
		ts = time.Now()
	}
	if kind != "snippet" {
		kind = "text"
	}
	if cipher == "" {
		cipher = "ChaCha20-Poly1305-AEAD"
	}
	msg := ChatMessage{
		ID:           newMessageID(),
		PeerID:       key,
		Dir:          dir,
		Kind:         kind,
		Label:        strings.TrimSpace(label),
		Content:      content,
		Cipher:       cipher,
		KeyExchange:  keyExchange,
		AEADVerified: true,
		Delivered:    delivered,
		Timestamp:    ts.UnixMilli(),
	}

	cs.mu.Lock()
	th, ok := cs.threads[key]
	if !ok {
		th = &ChatThread{
			PeerID:   key,
			ShortID:  shortPeerID(key),
			Alias:    alias,
			Messages: make([]ChatMessage, 0, 16),
		}
		cs.threads[key] = th
	}
	if strings.TrimSpace(alias) != "" {
		th.Alias = strings.TrimSpace(alias)
	}
	if th.Alias == "" {
		th.Alias = th.ShortID
	}
	if strings.TrimSpace(endpoint) != "" {
		th.Endpoint = strings.TrimSpace(endpoint)
	}
	if strings.TrimSpace(safetyNumber) != "" {
		th.SafetyNumber = strings.TrimSpace(safetyNumber)
	}

	th.Messages = append(th.Messages, msg)
	if len(th.Messages) > maxMessagesPerPeer {
		th.Messages = th.Messages[len(th.Messages)-maxMessagesPerPeer:]
	}
	if kind == "snippet" {
		if msg.Label != "" {
			th.LastMessage = "[DROP: " + msg.Label + "] " + firstLinePreview(content, 72)
		} else {
			th.LastMessage = "[DROP] " + firstLinePreview(content, 72)
		}
	} else {
		th.LastMessage = firstLinePreview(content, 96)
	}
	th.LastKind = kind
	th.LastTimestamp = msg.Timestamp
	if dir == "in" {
		th.Unread++
	}

	cs.pruneLocked()
	snap := cloneThread(th)
	cs.saveLocked()
	cs.mu.Unlock()

	return msg, snap
}

// MarkRead zeroes the unread counter for a peer thread.
func (cs *ChatStore) MarkRead(peerID string) int {
	key := normalizePeerKey(peerID)
	cs.mu.Lock()
	if th, ok := cs.threads[key]; ok {
		th.Unread = 0
		cs.saveLocked()
	}
	total := cs.totalUnreadLocked()
	cs.mu.Unlock()
	return total
}

// ClearThread deletes a thread from local history.
func (cs *ChatStore) ClearThread(peerID string) {
	key := normalizePeerKey(peerID)
	cs.mu.Lock()
	delete(cs.threads, key)
	cs.saveLocked()
	cs.mu.Unlock()
}

// TotalUnread returns the sum of unread messages across all threads.
func (cs *ChatStore) TotalUnread() int {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	return cs.totalUnreadLocked()
}

func (cs *ChatStore) totalUnreadLocked() int {
	total := 0
	for _, th := range cs.threads {
		total += th.Unread
	}
	return total
}

// List returns all threads sorted by most recent message timestamp descending.
func (cs *ChatStore) List() []ChatThread {
	cs.mu.RLock()
	out := make([]ChatThread, 0, len(cs.threads))
	for _, th := range cs.threads {
		out = append(out, cloneThread(th))
	}
	cs.mu.RUnlock()

	sort.Slice(out, func(i, j int) bool {
		if out[i].LastTimestamp != out[j].LastTimestamp {
			return out[i].LastTimestamp > out[j].LastTimestamp
		}
		return out[i].PeerID < out[j].PeerID
	})
	return out
}

func cloneThread(th *ChatThread) ChatThread {
	cp := *th
	cp.Messages = make([]ChatMessage, len(th.Messages))
	copy(cp.Messages, th.Messages)
	return cp
}

func firstLinePreview(s string, maxLen int) string {
	clean := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(s, "\r", " "), "\n", " "))
	if len(clean) > maxLen {
		return clean[:maxLen-1] + "…"
	}
	return clean
}

func (cs *ChatStore) pruneLocked() {
	if len(cs.threads) <= maxThreadsStored {
		return
	}
	type pair struct {
		key string
		ts  int64
	}
	all := make([]pair, 0, len(cs.threads))
	for k, th := range cs.threads {
		all = append(all, pair{key: k, ts: th.LastTimestamp})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ts < all[j].ts })
	for i := 0; i < len(all)-maxThreadsStored; i++ {
		delete(cs.threads, all[i].key)
	}
}

func (cs *ChatStore) loadFromDisk() {
	data, err := os.ReadFile(cs.filePath)
	if err != nil || len(data) == 0 {
		return
	}
	var list []ChatThread
	if err := json.Unmarshal(data, &list); err != nil {
		return
	}
	cs.mu.Lock()
	for i := range list {
		th := list[i]
		if th.PeerID == "" {
			continue
		}
		cp := th
		cs.threads[normalizePeerKey(th.PeerID)] = &cp
	}
	cs.mu.Unlock()
}

func (cs *ChatStore) saveLocked() {
	if cs.filePath == "" {
		return
	}
	list := make([]ChatThread, 0, len(cs.threads))
	for _, th := range cs.threads {
		list = append(list, cloneThread(th))
	}
	data, err := json.Marshal(list)
	if err != nil {
		return
	}
	dir := filepath.Dir(cs.filePath)
	_ = os.MkdirAll(dir, 0700)
	tmp := cs.filePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err == nil {
		_ = os.Rename(tmp, cs.filePath)
	}
}
