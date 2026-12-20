package identity

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestSignedPeerInviteRoundtripAndTamperRejection(t *testing.T) {
	id, err := Generate("Harbor-Relay")
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}
	now := time.Now().UTC()
	inv, err := CreatePeerInvite(id, "192.168.1.42:42069", now)
	if err != nil {
		t.Fatalf("CreatePeerInvite failed: %v", err)
	}
	if !strings.HasPrefix(inv.InviteURI, "zothnet://peer?") {
		t.Fatalf("unexpected invite URI prefix: %s", inv.InviteURI)
	}
	if len(inv.InviteURI) > 320 {
		t.Fatalf("invite URI too long for compact QR (%d chars): %s", len(inv.InviteURI), inv.InviteURI)
	}

	parsed, err := ParseAndVerifyPeerInvite(inv.InviteURI, now.Add(30*time.Second))
	if err != nil {
		t.Fatalf("ParseAndVerifyPeerInvite failed on valid URI: %v", err)
	}
	if parsed.NodeID != id.NodeID() || parsed.SignPubHex != id.SignPubHex || parsed.Endpoint != "192.168.1.42:42069" {
		t.Fatalf("parsed invite mismatch: %+v", parsed)
	}
	if parsed.SafetyNumber != id.SafetyNumber() {
		t.Fatalf("safety number mismatch: got %q want %q", parsed.SafetyNumber, id.SafetyNumber())
	}

	// Tamper helper
	tamperQuery := func(key, val string) string {
		u, err := url.Parse(inv.InviteURI)
		if err != nil {
			t.Fatal(err)
		}
		q := u.Query()
		q.Set(key, val)
		u.RawQuery = q.Encode()
		return u.String()
	}

	if _, err := ParseAndVerifyPeerInvite(tamperQuery("a", "Evil-MITM"), now); err == nil {
		t.Fatal("expected tampered alias to fail Ed25519 signature verification")
	}
	if _, err := ParseAndVerifyPeerInvite(tamperQuery("e", "10.0.0.99:42069"), now); err == nil {
		t.Fatal("expected tampered endpoint to fail Ed25519 signature verification")
	}
	// Flip first char of signature
	badSig := inv.SignatureB64
	if badSig[0] == 'A' {
		badSig = "B" + badSig[1:]
	} else {
		badSig = "A" + badSig[1:]
	}
	if _, err := ParseAndVerifyPeerInvite(tamperQuery("g", badSig), now); err == nil {
		t.Fatal("expected tampered Ed25519 signature to be rejected")
	}
	// Expired invite
	if _, err := ParseAndVerifyPeerInvite(inv.InviteURI, now.Add(MaxInviteAge+time.Hour)); err == nil {
		t.Fatal("expected expired invite to be rejected")
	}
	// Wrong scheme
	if _, err := ParseAndVerifyPeerInvite("https://evil.example/peer?v=1", now); err == nil {
		t.Fatal("expected non-zothnet scheme to be rejected")
	}
}
