package identity

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/curve25519"
)

var stealthPrefixes = []string{
	"Ghost", "Cipher", "Phantom", "Shadow", "Obsidian",
	"Spectral", "Vortex", "Mirage", "Nexus", "Zero",
	"Echo", "Apex", "Silent", "Sovereign", "Krypton",
	"Vector", "Quantum", "Drift", "Pulse", "Enclave",
}

// GenerateStealthAlias creates an anonymous, hardware-agnostic stealth moniker.
// Derives an evocative pseudonym from the cryptographic key and high-entropy seed.
func GenerateStealthAlias(boxPub [32]byte) string {
	h := sha256.Sum256(boxPub[:])
	idx := int(binary.BigEndian.Uint16(h[0:2])) % len(stealthPrefixes)
	suffix := hex.EncodeToString(h[2:5]) // 6 hex digits
	return fmt.Sprintf("%s-%s", stealthPrefixes[idx], strings.ToUpper(suffix))
}

// IsHardwareLeakingAlias checks if an alias contains hardware brands, device models, or OS names.
func IsHardwareLeakingAlias(alias string) bool {
	lower := strings.ToLower(strings.TrimSpace(alias))
	if lower == "" {
		return true
	}
	hardwareTerms := []string{
		"pixel", "galaxy", "samsung", "iphone", "ipad", "apple", "xiaomi",
		"redmi", "oneplus", "huawei", "motorola", "moto", "oppo", "vivo",
		"realme", "sony", "xperia", "lg", "nokia", "asus", "rog", "lenovo",
		"thinkpad", "macbook", "imac", "dell", "alienware", "hp", "pavilion",
		"surface", "desktop", "laptop", "android", "windows", "linux", "darwin",
		"phone", "tablet", "pc", "computer", "device", "blazer", "cheetah",
		"panther", "caiman", "komodo", "husky", "shiba", "tokay", "raven",
	}
	for _, term := range hardwareTerms {
		if strings.Contains(lower, term) {
			return true
		}
	}
	return false
}

// Identity represents the sovereign cryptographic identity of a ZothNet node.
type Identity struct {
	mu          sync.RWMutex
	Alias       string    `json:"alias"`
	SignPubHex  string    `json:"sign_pub_hex"`  // Ed25519 public key (hex)
	SignPrivHex string    `json:"sign_priv_hex"` // Ed25519 private key (hex)
	BoxPubHex   string    `json:"box_pub_hex"`   // X25519 encryption public key (hex)
	BoxPrivHex  string    `json:"box_priv_hex"`  // X25519 encryption private key (hex)
	CreatedAt   time.Time `json:"created_at"`
	FilePath    string    `json:"-"` // Local storage path

	// In-memory key instances
	SignPub  ed25519.PublicKey  `json:"-"`
	SignPriv ed25519.PrivateKey `json:"-"`
	BoxPub   [32]byte           `json:"-"`
	BoxPriv  [32]byte           `json:"-"`
}

// Generate creates a brand-new sovereign Ed25519 + X25519 keypair.
// Shields hardware identity: If no alias is provided or if the alias contains
// hardware markers (e.g. Pixel, Laptop), it automatically generates a sovereign stealth pseudonym.
func Generate(alias string) (*Identity, error) {
	// 1. Generate Ed25519 signing keypair
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("failed to generate ed25519 key: %w", err)
	}

	// 2. Generate X25519 key exchange keypair
	var boxPriv [32]byte
	if _, err := io.ReadFull(rand.Reader, boxPriv[:]); err != nil {
		return nil, fmt.Errorf("failed to generate x25519 scalar: %w", err)
	}
	// Clamp X25519 scalar per RFC 7748
	boxPriv[0] &= 248
	boxPriv[31] &= 127
	boxPriv[31] |= 64

	var boxPub [32]byte
	curve25519.ScalarBaseMult(&boxPub, &boxPriv)

	// OpSec Shielding: Never leak hardware or OS hostname
	if alias == "" || IsHardwareLeakingAlias(alias) {
		alias = GenerateStealthAlias(boxPub)
		log.Printf("[ZothNet OpSec] Hardware-shielded sovereign alias generated: %s", alias)
	}

	id := &Identity{
		Alias:       alias,
		SignPubHex:  hex.EncodeToString(pub),
		SignPrivHex: hex.EncodeToString(priv),
		BoxPubHex:   hex.EncodeToString(boxPub[:]),
		BoxPrivHex:  hex.EncodeToString(boxPriv[:]),
		CreatedAt:   time.Now().UTC(),
		SignPub:     pub,
		SignPriv:    priv,
		BoxPub:      boxPub,
		BoxPriv:     boxPriv,
	}

	return id, nil
}

// NodeID returns the canonical self-authenticating address: zoth:<hex-box-pub>
func (id *Identity) NodeID() string {
	return "zoth:" + id.BoxPubHex
}

// ShortID returns a truncated readable address for logs & UI
func (id *Identity) ShortID() string {
	if len(id.BoxPubHex) >= 12 {
		return "zoth:" + id.BoxPubHex[:6] + ".." + id.BoxPubHex[len(id.BoxPubHex)-4:]
	}
	return id.NodeID()
}

// Fingerprint returns SHA-256 fingerprint of the public key
func (id *Identity) Fingerprint() string {
	sum := sha256.Sum256([]byte(id.BoxPubHex))
	return hex.EncodeToString(sum[:8])
}

// SafetyNumber returns a deterministic 16-digit (4x4) Signal-style Short Authentication
// String (SAS) derived from both Ed25519 signing and X25519 encryption public keys.
func (id *Identity) SafetyNumber() string {
	if id == nil {
		return "0000 0000 0000 0000"
	}
	return SafetyNumberForKeys(id.SignPubHex, id.BoxPubHex)
}

// SafetyNumberForKeys derives a 16-digit (4x4) Short Authentication String from
// hex-encoded Ed25519 and X25519 public keys via iterated SHA-256 stretching.
func SafetyNumberForKeys(signPubHex, boxPubHex string) string {
	sp := strings.ToLower(strings.TrimSpace(signPubHex))
	bp := strings.ToLower(strings.TrimSpace(boxPubHex))
	if bp == "" && sp == "" {
		return ""
	}
	seed := []byte("ZOTH_SAS_V1|" + sp + "|" + bp)
	digest := sha256.Sum256(seed)
	for i := 0; i < 64; i++ {
		var buf [64]byte
		copy(buf[:32], digest[:])
		copy(buf[32:], seed[:minInt(len(seed), 32)])
		digest = sha256.Sum256(buf[:])
	}
	return formatSASDigits(digest[:])
}

// PairwiseSafetyNumber computes a symmetric 16-digit (4x4) SAS shared between two peers
// so both devices render the exact same verification code regardless of who initiated.
func PairwiseSafetyNumber(localSignHex, localBoxHex, remoteSignHex, remoteBoxHex string) string {
	a := strings.ToLower(strings.TrimSpace(localBoxHex))
	b := strings.ToLower(strings.TrimSpace(remoteBoxHex))
	if a == "" || b == "" {
		if b != "" {
			return SafetyNumberForKeys(remoteSignHex, remoteBoxHex)
		}
		return SafetyNumberForKeys(localSignHex, localBoxHex)
	}
	sa := strings.ToLower(strings.TrimSpace(localSignHex))
	sb := strings.ToLower(strings.TrimSpace(remoteSignHex))

	// Include signing key only when both peers have it so symmetric beacons match identically
	var partA, partB string
	if sa != "" && sb != "" {
		partA = a + ":" + sa
		partB = b + ":" + sb
	} else {
		partA = a
		partB = b
	}
	if partA > partB {
		partA, partB = partB, partA
	}
	seed := []byte("ZOTH_PAIRWISE_SAS_V1|" + partA + "|" + partB)
	digest := sha256.Sum256(seed)
	for i := 0; i < 64; i++ {
		var buf [64]byte
		copy(buf[:32], digest[:])
		copy(buf[32:], seed[:minInt(len(seed), 32)])
		digest = sha256.Sum256(buf[:])
	}
	return formatSASDigits(digest[:])
}

func formatSASDigits(digest []byte) string {
	g0 := binary.BigEndian.Uint32(digest[0:4]) % 10000
	g1 := binary.BigEndian.Uint32(digest[4:8]) % 10000
	g2 := binary.BigEndian.Uint32(digest[8:12]) % 10000
	g3 := binary.BigEndian.Uint32(digest[12:16]) % 10000
	return fmt.Sprintf("%04d %04d %04d %04d", g0, g1, g2, g3)
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// GetAlias returns the node's current alias in a thread-safe manner.
func (id *Identity) GetAlias() string {
	if id == nil {
		return ""
	}
	id.mu.RLock()
	defer id.mu.RUnlock()
	return id.Alias
}

// SetAlias updates the identity's alias with OpSec validation and persists to disk.
func (id *Identity) SetAlias(newAlias string) error {
	trimmed := strings.TrimSpace(newAlias)
	if trimmed == "" || IsHardwareLeakingAlias(trimmed) {
		trimmed = GenerateStealthAlias(id.BoxPub)
	}
	id.mu.Lock()
	id.Alias = trimmed
	var data []byte
	var err error
	filePath := id.FilePath
	if filePath != "" {
		data, err = json.MarshalIndent(id, "", "  ")
	}
	id.mu.Unlock()

	if err != nil {
		return err
	}
	if filePath != "" {
		return os.WriteFile(filePath, data, 0600)
	}
	return nil
}

// RotateStealthAlias generates a novel stealth pseudonym and saves it to disk.
func (id *Identity) RotateStealthAlias() (string, error) {
	var randBytes [4]byte
	_, _ = io.ReadFull(rand.Reader, randBytes[:])
	idx := int(binary.BigEndian.Uint16(randBytes[0:2])) % len(stealthPrefixes)
	suffix := hex.EncodeToString(randBytes[2:4])
	newAlias := fmt.Sprintf("%s-%s", stealthPrefixes[idx], strings.ToUpper(suffix))

	id.mu.Lock()
	id.Alias = newAlias
	var data []byte
	var err error
	filePath := id.FilePath
	if filePath != "" {
		data, err = json.MarshalIndent(id, "", "  ")
	}
	id.mu.Unlock()

	if err != nil {
		return newAlias, err
	}
	if filePath != "" {
		_ = os.WriteFile(filePath, data, 0600)
	}
	return newAlias, nil
}

// LoadOrGenerate loads the identity from ~/.zothnet/identity.json, or creates one if absent.
// Automatically sanitizes any legacy hardware-leaking aliases.
func LoadOrGenerate(customPath string, alias string) (*Identity, error) {
	targetPath := customPath
	if targetPath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "."
		}
		targetPath = filepath.Join(home, ".zothnet", "identity.json")
	}

	if _, err := os.Stat(targetPath); err == nil {
		// File exists, load it
		data, err := os.ReadFile(targetPath)
		if err != nil {
			return nil, fmt.Errorf("failed to read identity file: %w", err)
		}
		var id Identity
		if err := json.Unmarshal(data, &id); err != nil {
			return nil, fmt.Errorf("invalid identity json: %w", err)
		}

		// Restore raw byte slices
		signPub, err := hex.DecodeString(id.SignPubHex)
		if err != nil {
			return nil, fmt.Errorf("invalid sign_pub_hex: %w", err)
		}
		signPriv, err := hex.DecodeString(id.SignPrivHex)
		if err != nil {
			return nil, fmt.Errorf("invalid sign_priv_hex: %w", err)
		}
		boxPubSlice, err := hex.DecodeString(id.BoxPubHex)
		if err != nil || len(boxPubSlice) != 32 {
			return nil, fmt.Errorf("invalid box_pub_hex: %w", err)
		}
		boxPrivSlice, err := hex.DecodeString(id.BoxPrivHex)
		if err != nil || len(boxPrivSlice) != 32 {
			return nil, fmt.Errorf("invalid box_priv_hex: %w", err)
		}

		id.SignPub = ed25519.PublicKey(signPub)
		id.SignPriv = ed25519.PrivateKey(signPriv)
		copy(id.BoxPub[:], boxPubSlice)
		copy(id.BoxPriv[:], boxPrivSlice)
		id.FilePath = targetPath

		// OpSec Shielding: If existing identity contains a hardware-leaking alias, sanitize it!
		if IsHardwareLeakingAlias(id.Alias) {
			orig := id.Alias
			id.Alias = GenerateStealthAlias(id.BoxPub)
			log.Printf("[ZothNet OpSec] Sanitized hardware-leaking alias '%s' -> '%s' in %s", orig, id.Alias, targetPath)
			if savedData, err := json.MarshalIndent(&id, "", "  "); err == nil {
				_ = os.WriteFile(targetPath, savedData, 0600)
			}
		}

		// If user explicitly passed a non-hardware alias via CLI/flag, apply it
		if alias != "" && !IsHardwareLeakingAlias(alias) && alias != id.Alias {
			id.Alias = alias
			if savedData, err := json.MarshalIndent(&id, "", "  "); err == nil {
				_ = os.WriteFile(targetPath, savedData, 0600)
			}
		}

		return &id, nil
	}

	// Generate fresh identity
	id, err := Generate(alias)
	if err != nil {
		return nil, err
	}
	id.FilePath = targetPath

	// Ensure parent directory exists
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create directory %s: %w", dir, err)
	}

	// Serialize with 0600 permissions (private key protection)
	data, err := json.MarshalIndent(id, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to serialize identity: %w", err)
	}

	if err := os.WriteFile(targetPath, data, 0600); err != nil {
		return nil, fmt.Errorf("failed to save identity file: %w", err)
	}

	return id, nil
}

// CleanNodeID strips any "zoth:" prefix and returns clean hex
func CleanNodeID(raw string) string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "zoth:")
	return strings.ToLower(raw)
}
