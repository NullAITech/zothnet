package identity

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// MaxInviteAge is the default validity window for a signed QR peer trust invite.
const MaxInviteAge = 30 * 24 * time.Hour

// MaxInviteFutureSkew guards against forged far-future timestamps.
const MaxInviteFutureSkew = 10 * time.Minute

// SignedPeerInvite represents a compact, Ed25519-signed ZothNet peer trust invite
// suitable for encoding into a local SVG QR code (zothnet://peer?...).
type SignedPeerInvite struct {
	Version      string `json:"version"`
	InviteURI    string `json:"invite_uri"`
	Alias        string `json:"alias"`
	NodeID       string `json:"node_id"`
	ShortID      string `json:"short_id"`
	BoxPubHex    string `json:"box_pub_hex"`
	SignPubHex   string `json:"sign_pub_hex"`
	Fingerprint  string `json:"fingerprint"`
	SafetyNumber string `json:"safety_number"`
	Endpoint     string `json:"endpoint,omitempty"`
	Timestamp    int64  `json:"timestamp"`
	SignatureB64 string `json:"signature"`
}

func inviteSignPreimage(version, alias, boxPubHex, signPubHex, endpoint string, ts int64) []byte {
	s := fmt.Sprintf("ZOTHNET_INVITE_V1|%s|%s|%s|%s|%s|%d",
		strings.TrimSpace(version),
		strings.TrimSpace(alias),
		strings.ToLower(strings.TrimSpace(boxPubHex)),
		strings.ToLower(strings.TrimSpace(signPubHex)),
		strings.TrimSpace(endpoint),
		ts,
	)
	return []byte(s)
}

// CreatePeerInvite builds and Ed25519-signs a compact zothnet://peer?... trust invite URI.
func CreatePeerInvite(id *Identity, endpoint string, now time.Time) (*SignedPeerInvite, error) {
	if id == nil || len(id.SignPriv) != ed25519.PrivateKeySize {
		return nil, errors.New("identity signing key unavailable")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	alias := strings.TrimSpace(id.GetAlias())
	if len(alias) > 24 {
		alias = alias[:24]
	}
	ep := strings.TrimSpace(endpoint)
	ts := now.Unix()
	ver := "1"

	preimage := inviteSignPreimage(ver, alias, id.BoxPubHex, id.SignPubHex, ep, ts)
	sig := ed25519.Sign(id.SignPriv, preimage)

	b64 := base64.RawURLEncoding
	boxB64 := b64.EncodeToString(id.BoxPub[:])
	signB64 := b64.EncodeToString(id.SignPub)
	sigB64 := b64.EncodeToString(sig)

	q := url.Values{}
	q.Set("v", ver)
	q.Set("a", alias)
	q.Set("b", boxB64)
	q.Set("s", signB64)
	if ep != "" {
		q.Set("e", ep)
	}
	q.Set("t", strconv.FormatInt(ts, 10))
	q.Set("g", sigB64)

	uri := "zothnet://peer?" + q.Encode()
	return &SignedPeerInvite{
		Version:      ver,
		InviteURI:    uri,
		Alias:        alias,
		NodeID:       id.NodeID(),
		ShortID:      id.ShortID(),
		BoxPubHex:    strings.ToLower(id.BoxPubHex),
		SignPubHex:   strings.ToLower(id.SignPubHex),
		Fingerprint:  id.Fingerprint(),
		SafetyNumber: id.SafetyNumber(),
		Endpoint:     ep,
		Timestamp:    ts,
		SignatureB64: sigB64,
	}, nil
}

// ParseAndVerifyPeerInvite parses a compact zothnet://peer?... invite URI and
// strictly verifies its Ed25519 signature, key lengths, and timestamp bounds.
func ParseAndVerifyPeerInvite(rawURI string, now time.Time) (*SignedPeerInvite, error) {
	trimmed := strings.TrimSpace(rawURI)
	if trimmed == "" {
		return nil, errors.New("empty invite URI")
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return nil, fmt.Errorf("malformed invite URI: %w", err)
	}
	if !strings.EqualFold(u.Scheme, "zothnet") || !strings.EqualFold(u.Host, "peer") {
		return nil, errors.New("invite URI must start with zothnet://peer?")
	}

	q := u.Query()
	ver := strings.TrimSpace(q.Get("v"))
	if ver == "" {
		ver = "1"
	}
	if ver != "1" {
		return nil, fmt.Errorf("unsupported invite version %q", ver)
	}

	alias := strings.TrimSpace(q.Get("a"))
	ep := strings.TrimSpace(q.Get("e"))
	tsStr := strings.TrimSpace(q.Get("t"))
	ts, err := strconv.ParseInt(tsStr, 10, 64)
	if err != nil || ts <= 0 {
		return nil, errors.New("invalid invite timestamp")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	issuedAt := time.Unix(ts, 0)
	if issuedAt.After(now.Add(MaxInviteFutureSkew)) {
		return nil, errors.New("invite timestamp is in the future")
	}
	if now.Sub(issuedAt) > MaxInviteAge {
		return nil, errors.New("invite has expired")
	}

	b64 := base64.RawURLEncoding
	boxBytes, err := b64.DecodeString(strings.TrimSpace(q.Get("b")))
	if err != nil || len(boxBytes) != 32 {
		return nil, errors.New("invalid x25519 box public key in invite")
	}
	signBytes, err := b64.DecodeString(strings.TrimSpace(q.Get("s")))
	if err != nil || len(signBytes) != ed25519.PublicKeySize {
		return nil, errors.New("invalid ed25519 sign public key in invite")
	}
	sigB64 := strings.TrimSpace(q.Get("g"))
	sigBytes, err := b64.DecodeString(sigB64)
	if err != nil || len(sigBytes) != ed25519.SignatureSize {
		return nil, errors.New("invalid ed25519 signature in invite")
	}

	boxHex := hex.EncodeToString(boxBytes)
	signHex := hex.EncodeToString(signBytes)

	preimage := inviteSignPreimage(ver, alias, boxHex, signHex, ep, ts)
	if !ed25519.Verify(ed25519.PublicKey(signBytes), preimage, sigBytes) {
		return nil, errors.New("invalid ed25519 invite signature")
	}

	if alias == "" || IsHardwareLeakingAlias(alias) {
		alias = "Trusted-" + strings.ToUpper(boxHex[:6])
	}
	sum := sha256.Sum256([]byte(boxHex))
	fp := hex.EncodeToString(sum[:8])
	shortID := "zoth:" + boxHex[:6] + ".." + boxHex[len(boxHex)-4:]

	return &SignedPeerInvite{
		Version:      ver,
		InviteURI:    trimmed,
		Alias:        alias,
		NodeID:       "zoth:" + boxHex,
		ShortID:      shortID,
		BoxPubHex:    boxHex,
		SignPubHex:   signHex,
		Fingerprint:  fp,
		SafetyNumber: SafetyNumberForKeys(signHex, boxHex),
		Endpoint:     ep,
		Timestamp:    ts,
		SignatureB64: sigB64,
	}, nil
}
