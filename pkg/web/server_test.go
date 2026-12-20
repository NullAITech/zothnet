package web

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/1nc0gn30/zothnet/pkg/discovery"
	"github.com/1nc0gn30/zothnet/pkg/identity"
	"github.com/1nc0gn30/zothnet/pkg/mesh"
	"github.com/1nc0gn30/zothnet/pkg/onion"
)

func TestRateLimiter_TokenBucket(t *testing.T) {
	// Rate limiter with 5 tokens capacity, 2 tokens/sec refill
	lim := NewIPRateLimiter(2.0, 5.0)

	testIP := "192.168.1.100"

	// First 5 requests should pass
	for i := 0; i < 5; i++ {
		if !lim.Allow(testIP) {
			t.Fatalf("request %d should have been allowed within burst capacity", i+1)
		}
	}

	// 6th request immediately after should be blocked (capacity exhausted)
	if lim.Allow(testIP) {
		t.Fatalf("request 6 should have been rejected (bucket depleted)")
	}

	// Sleep 600ms (refills ~1.2 tokens)
	time.Sleep(600 * time.Millisecond)

	// Next request should pass
	if !lim.Allow(testIP) {
		t.Fatalf("request after refill should have been allowed")
	}

	// Distinct IP should have its own full bucket
	otherIP := "10.0.0.1"
	if !lim.Allow(otherIP) {
		t.Fatalf("distinct IP should have had an independent fresh bucket")
	}
}

func TestRateLimitMiddleware_HTTP429(t *testing.T) {
	lim := NewIPRateLimiter(1.0, 2.0)
	handler := RateLimitMiddleware(lim, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	}))

	req1 := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	req1.RemoteAddr = "192.0.2.1:12345"
	rr1 := httptest.NewRecorder()
	handler.ServeHTTP(rr1, req1)
	if rr1.Code != http.StatusOK {
		t.Fatalf("request 1 expected 200, got %d", rr1.Code)
	}

	req2 := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	req2.RemoteAddr = "192.0.2.1:12345"
	rr2 := httptest.NewRecorder()
	handler.ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Fatalf("request 2 expected 200, got %d", rr2.Code)
	}

	// 3rd request should hit HTTP 429
	req3 := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	req3.RemoteAddr = "192.0.2.1:12345"
	rr3 := httptest.NewRecorder()
	handler.ServeHTTP(rr3, req3)
	if rr3.Code != http.StatusTooManyRequests {
		t.Fatalf("request 3 expected 429 Too Many Requests, got %d", rr3.Code)
	}
	if !strings.Contains(rr3.Body.String(), "rate limit exceeded") {
		t.Fatalf("expected rate limit error message in body, got: %s", rr3.Body.String())
	}
}

func TestCORSMiddleware(t *testing.T) {
	handler := corsMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("payload"))
	}))

	newReq := func(method, origin string) *http.Request {
		req := httptest.NewRequest(method, "/api/status", nil)
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		return req
	}

	// Loopback origin is reflected with Vary.
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, newReq(http.MethodGet, "http://127.0.0.1:3000"))
	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "http://127.0.0.1:3000" {
		t.Fatalf("loopback Origin must be reflected, got %q", got)
	}
	if rr.Header().Get("Vary") != "Origin" {
		t.Fatalf("reflected CORS must carry Vary: Origin")
	}

	// Evil origins are never echoed.
	for _, evil := range []string{"https://evil.example", "http://127.0.0.1.evil.com", "http://localhost.evil.com"} {
		rrEvil := httptest.NewRecorder()
		handler.ServeHTTP(rrEvil, newReq(http.MethodGet, evil))
		if got := rrEvil.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("evil Origin %q must not be echoed, got %q", evil, got)
		}
	}

	// No Origin header: no echo, request still served.
	rrPlain := httptest.NewRecorder()
	handler.ServeHTTP(rrPlain, newReq(http.MethodGet, ""))
	if rrPlain.Code != http.StatusOK {
		t.Fatalf("GET without Origin expected 200 OK, got %d", rrPlain.Code)
	}
	if got := rrPlain.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("absent Origin must not be echoed, got %q", got)
	}

	// OPTIONS preflight still answers 200.
	rrOpt := httptest.NewRecorder()
	handler.ServeHTTP(rrOpt, newReq(http.MethodOptions, "http://localhost:3000"))
	if rrOpt.Code != http.StatusOK {
		t.Fatalf("OPTIONS preflight expected 200 OK, got %d", rrOpt.Code)
	}
}

func TestIsLoopbackOrigin(t *testing.T) {
	for _, ok := range []string{
		"http://127.0.0.1", "http://127.0.0.1:3000", "http://localhost:8080",
		"http://[::1]:5173", "http://localhost/x",
	} {
		if !isLoopbackOrigin(ok) {
			t.Errorf("expected loopback Origin %q to be trusted", ok)
		}
	}
	for _, bad := range []string{
		"", "null", "https://evil.example", "http://127.0.0.1.evil.com",
		"http://localhost.evil.com", "http://169.254.169.254", "file://etc",
	} {
		if isLoopbackOrigin(bad) {
			t.Errorf("expected Origin %q to be rejected", bad)
		}
	}
}

func TestOriginGateMiddleware(t *testing.T) {
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := originGateMiddleware(inner)

	// Cross-origin POST is refused before reaching the handler.
	req := httptest.NewRequest(http.MethodPost, "/api/ledger/send", strings.NewReader(`{}`))
	req.Header.Set("Origin", "https://evil.example")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("evil-origin POST expected 403, got %d", rr.Code)
	}

	// Cross-origin GET passes through (browser enforces the missing echo).
	reqGet := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	reqGet.Header.Set("Origin", "https://evil.example")
	rrGet := httptest.NewRecorder()
	handler.ServeHTTP(rrGet, reqGet)
	if rrGet.Code != http.StatusOK {
		t.Fatalf("evil-origin GET expected passthrough 200, got %d", rrGet.Code)
	}

	// Loopback POST passes through.
	reqOk := httptest.NewRequest(http.MethodPost, "/api/ledger/send", strings.NewReader(`{}`))
	reqOk.Header.Set("Origin", "http://127.0.0.1:3000")
	rrOk := httptest.NewRecorder()
	handler.ServeHTTP(rrOk, reqOk)
	if rrOk.Code != http.StatusOK {
		t.Fatalf("loopback POST expected passthrough 200, got %d", rrOk.Code)
	}
}

func TestDecodeJSONBodyCapsAndRejects(t *testing.T) {
	newReq := func(body string) (*httptest.ResponseRecorder, *http.Request, bool) {
		req := httptest.NewRequest(http.MethodPost, "/api/x", strings.NewReader(body))
		rr := httptest.NewRecorder()
		var dst map[string]interface{}
		ok := decodeJSONBody(rr, req, &dst, maxJSONBodyBytes)
		return rr, req, ok
	}

	rr, _, ok := newReq(`{"a":1}`)
	if !ok || rr.Code != http.StatusOK {
		t.Fatalf("valid JSON must decode")
	}

	rrBad, _, okBad := newReq(`{nope`)
	if okBad || rrBad.Code != http.StatusBadRequest {
		t.Fatalf("malformed JSON must 400, got ok=%v code=%d", okBad, rrBad.Code)
	}

	big := httptest.NewRequest(http.MethodPost, "/api/x", strings.NewReader(strings.Repeat("y", maxJSONBodyBytes+8)))
	rrBig := httptest.NewRecorder()
	var dstBig map[string]interface{}
	if decodeJSONBody(rrBig, big, &dstBig, maxJSONBodyBytes) {
		t.Fatalf("oversize body must be rejected")
	}
	if rrBig.Code != http.StatusBadRequest {
		t.Fatalf("oversize body expected 400, got %d", rrBig.Code)
	}
}

func TestSecurityHeadersMiddleware(t *testing.T) {
	handler := securityHeadersMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if got := rr.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("expected nosniff, got %q", got)
	}
	if csp := rr.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "frame-ancestors") {
		t.Fatalf("expected frame-ancestors CSP, got %q", csp)
	}
	if got := rr.Header().Get("X-Frame-Options"); got != "" {
		t.Fatalf("fleet rule: no X-Frame-Options header, got %q", got)
	}
	if got := rr.Header().Get("Referrer-Policy"); got == "" {
		t.Fatalf("expected Referrer-Policy to be set")
	}
}

func TestCircuitsAPIEndpoints(t *testing.T) {
	srv := NewServer(nil, "127.0.0.1:19081")
	defer srv.Stop()
	h := srv.Handler()

	// 1. GET /api/circuits
	req := httptest.NewRequest(http.MethodGet, "/api/circuits", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("GET /api/circuits expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
	var snap map[string]interface{}
	if err := json.Unmarshal(rr.Body.Bytes(), &snap); err != nil {
		t.Fatalf("failed to decode /api/circuits JSON: %v", err)
	}
	if snap["wire_frame_size"] != float64(1280) {
		t.Fatalf("expected wire_frame_size=1280, got %v", snap["wire_frame_size"])
	}

	// 2. POST /api/circuits/config updates hop mode, shield, transport, chaff
	cfgReq := httptest.NewRequest(http.MethodPost, "/api/circuits/config",
		strings.NewReader(`{"hop_mode":"5hop","security_shield":"safest","transport":"quic-noise","chaff_level":"max"}`))
	cfgReq.Header.Set("Origin", "http://127.0.0.1:19081")
	cfgRR := httptest.NewRecorder()
	h.ServeHTTP(cfgRR, cfgReq)
	if cfgRR.Code != http.StatusOK {
		t.Fatalf("POST /api/circuits/config expected 200, got %d: %s", cfgRR.Code, cfgRR.Body.String())
	}
	var cfgResp struct {
		Status string `json:"status"`
		Config struct {
			HopMode        string `json:"hop_mode"`
			HopCount       int    `json:"hop_count"`
			SecurityShield string `json:"security_shield"`
			Transport      string `json:"transport"`
			ChaffLevel     string `json:"chaff_level"`
		} `json:"config"`
	}
	if err := json.Unmarshal(cfgRR.Body.Bytes(), &cfgResp); err != nil {
		t.Fatalf("decode config resp: %v", err)
	}
	if cfgResp.Config.HopMode != "paranoid-5hop" || cfgResp.Config.HopCount != 5 ||
		cfgResp.Config.SecurityShield != "safest" || cfgResp.Config.Transport != "quic-noise" ||
		cfgResp.Config.ChaffLevel != "max" {
		t.Fatalf("unexpected config after POST: %+v", cfgResp.Config)
	}

	// 3. POST /api/circuits/isolate creates isolated per-domain circuit
	isoReq := httptest.NewRequest(http.MethodPost, "/api/circuits/isolate",
		strings.NewReader(`{"domain":"vault.zoth"}`))
	isoRR := httptest.NewRecorder()
	h.ServeHTTP(isoRR, isoReq)
	if isoRR.Code != http.StatusOK {
		t.Fatalf("POST /api/circuits/isolate expected 200, got %d: %s", isoRR.Code, isoRR.Body.String())
	}
	if !strings.Contains(isoRR.Body.String(), `"vault.zoth"`) {
		t.Fatalf("expected vault.zoth in isolate response: %s", isoRR.Body.String())
	}

	// 4. POST /api/circuits/new-identity rotates identity and scrubs isolated sessions
	rotReq := httptest.NewRequest(http.MethodPost, "/api/circuits/new-identity", nil)
	rotRR := httptest.NewRecorder()
	h.ServeHTTP(rotRR, rotReq)
	if rotRR.Code != http.StatusOK {
		t.Fatalf("POST /api/circuits/new-identity expected 200, got %d: %s", rotRR.Code, rotRR.Body.String())
	}
	var rotResp struct {
		Status           string `json:"status"`
		ScrubbedSessions int    `json:"scrubbed_sessions"`
		IdentityEpoch    uint64 `json:"identity_epoch"`
		GuardPreserved   bool   `json:"guard_preserved"`
	}
	if err := json.Unmarshal(rotRR.Body.Bytes(), &rotResp); err != nil {
		t.Fatalf("decode rotate resp: %v", err)
	}
	if rotResp.Status != "rotated" || rotResp.ScrubbedSessions != 1 || rotResp.IdentityEpoch != 2 || !rotResp.GuardPreserved {
		t.Fatalf("unexpected new-identity response: %+v", rotResp)
	}

	// 5. Cross-origin CSRF write to /api/circuits/new-identity must be blocked with 403
	evilReq := httptest.NewRequest(http.MethodPost, "/api/circuits/new-identity", nil)
	evilReq.Header.Set("Origin", "https://evil.example")
	evilRR := httptest.NewRecorder()
	h.ServeHTTP(evilRR, evilReq)
	if evilRR.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on evil-origin POST /api/circuits/new-identity, got %d", evilRR.Code)
	}
}

func TestRateLimiterIgnoresSpoofedXFF(t *testing.T) {
	lim := NewIPRateLimiter(1.0, 1.0)
	handler := RateLimitMiddleware(lim, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req1 := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	req1.RemoteAddr = "127.0.0.1:41001"
	req1.Header.Set("X-Forwarded-For", "1.2.3.4")
	rr1 := httptest.NewRecorder()
	handler.ServeHTTP(rr1, req1)
	if rr1.Code != http.StatusOK {
		t.Fatalf("first request expected 200, got %d", rr1.Code)
	}

	req2 := httptest.NewRequest(http.MethodGet, "/api/status", nil)
	req2.RemoteAddr = "127.0.0.1:41002"
	req2.Header.Set("X-Forwarded-For", "5.6.7.8")
	rr2 := httptest.NewRecorder()
	handler.ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusTooManyRequests {
		t.Fatalf("spoofed X-Forwarded-For must not bypass loopback rate limit, got %d", rr2.Code)
	}
}

func TestSanitizeDispositionFilename(t *testing.T) {
	got := sanitizeDispositionFilename("../../evil\"\r\nX-Injected: 1.txt")
	if strings.ContainsAny(got, "\"\r\n/\\") {
		t.Fatalf("unsafe characters leaked into Content-Disposition filename: %q", got)
	}
}

func getFreeUDPPort(t *testing.T) int {
	addr, err := net.ResolveUDPAddr("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	conn, err := net.ListenUDP("udp4", addr)
	if err != nil {
		t.Fatal(err)
	}
	port := conn.LocalAddr().(*net.UDPAddr).Port
	_ = conn.Close()
	return port
}

func TestNearbyWifiAPIEndpoints(t *testing.T) {
	portA := getFreeUDPPort(t)
	portB := getFreeUDPPort(t)

	idA, err := identity.Generate("Apex-API-A")
	if err != nil {
		t.Fatal(err)
	}
	idB, err := identity.Generate("Apex-API-B")
	if err != nil {
		t.Fatal(err)
	}

	nodeA, err := mesh.NewNode(idA, portA)
	if err != nil {
		t.Fatal(err)
	}
	nodeA.SetGuard(onion.NewGuardWithRate(1000))
	if err := nodeA.Start(); err != nil {
		t.Fatal(err)
	}
	defer nodeA.Stop()

	nodeB, err := mesh.NewNode(idB, portB)
	if err != nil {
		t.Fatal(err)
	}
	nodeB.SetGuard(onion.NewGuardWithRate(1000))
	if err := nodeB.Start(); err != nil {
		t.Fatal(err)
	}
	defer nodeB.Stop()

	srvA := NewServer(nodeA, "127.0.0.1:19082")
	defer srvA.Stop()
	h := srvA.Handler()

	// 1. GET /api/nearby/beacon returns signed TXT beacon
	bReq := httptest.NewRequest(http.MethodGet, "/api/nearby/beacon", nil)
	bRR := httptest.NewRecorder()
	h.ServeHTTP(bRR, bReq)
	if bRR.Code != http.StatusOK {
		t.Fatalf("GET /api/nearby/beacon expected 200, got %d: %s", bRR.Code, bRR.Body.String())
	}
	if !strings.Contains(bRR.Body.String(), idA.BoxPubHex) {
		t.Fatalf("beacon response missing local box_pub_hex")
	}

	// 2. POST /api/nearby/inject rejects tampered signature with 400
	txtB, err := nodeB.SignedPresenceBeacon()
	if err != nil {
		t.Fatal(err)
	}
	badBody, _ := json.Marshal(discovery.NearbyInjectRequest{
		BoxPubHex:       txtB.BoxPubHex,
		SignPubHex:      txtB.SignPubHex,
		Fingerprint:     txtB.Fingerprint,
		Alias:           "Forged-Node",
		IP:              "127.0.0.1",
		Port:            portB,
		Transport:       discovery.TransportMDNS,
		BeaconVersion:   txtB.Version,
		BeaconTimestamp: txtB.Timestamp,
		BeaconNonce:     txtB.Nonce,
		BeaconSignature: txtB.Signature,
	})
	badReq := httptest.NewRequest(http.MethodPost, "/api/nearby/inject", strings.NewReader(string(badBody)))
	badRR := httptest.NewRecorder()
	h.ServeHTTP(badRR, badReq)
	if badRR.Code != http.StatusBadRequest {
		t.Fatalf("tampered inject expected 400, got %d: %s", badRR.Code, badRR.Body.String())
	}

	// 3. POST /api/nearby/inject accepts genuine signed peer from Android bridge
	goodBody, _ := json.Marshal(map[string]interface{}{
		"bridge": "android-wifi-v1.4",
		"peers": []discovery.NearbyInjectRequest{{
			BoxPubHex:       txtB.BoxPubHex,
			SignPubHex:      txtB.SignPubHex,
			Fingerprint:     txtB.Fingerprint,
			Alias:           txtB.Alias,
			DeviceAddress:   "02:11:22:33:44:55",
			IP:              "127.0.0.1",
			Port:            portB,
			Transport:       discovery.TransportWifiDirect,
			RSSI:            -49,
			BeaconVersion:   txtB.Version,
			BeaconTimestamp: txtB.Timestamp,
			BeaconNonce:     txtB.Nonce,
			BeaconSignature: txtB.Signature,
		}},
	})
	goodReq := httptest.NewRequest(http.MethodPost, "/api/nearby/inject", strings.NewReader(string(goodBody)))
	goodRR := httptest.NewRecorder()
	h.ServeHTTP(goodRR, goodReq)
	if goodRR.Code != http.StatusOK {
		t.Fatalf("valid inject expected 200, got %d: %s", goodRR.Code, goodRR.Body.String())
	}

	// 4. GET /api/nearby lists merged verified peer
	listReq := httptest.NewRequest(http.MethodGet, "/api/nearby", nil)
	listRR := httptest.NewRecorder()
	h.ServeHTTP(listRR, listReq)
	if listRR.Code != http.StatusOK {
		t.Fatalf("GET /api/nearby expected 200, got %d", listRR.Code)
	}
	var snap discovery.NearbySnapshot
	if err := json.Unmarshal(listRR.Body.Bytes(), &snap); err != nil {
		t.Fatal(err)
	}
	if snap.Count < 1 || snap.VerifiedCount < 1 || !snap.AndroidBridgeActive {
		t.Fatalf("unexpected nearby snapshot: %+v", snap)
	}

	// 5. POST /api/nearby/connect initiates handshake over IP:Port
	connReq := httptest.NewRequest(http.MethodPost, "/api/nearby/connect",
		strings.NewReader(fmt.Sprintf(`{"peer_id":%q}`, idB.NodeID())))
	connRR := httptest.NewRecorder()
	h.ServeHTTP(connRR, connReq)
	if connRR.Code != http.StatusOK {
		t.Fatalf("POST /api/nearby/connect expected 200, got %d: %s", connRR.Code, connRR.Body.String())
	}

	// 6. POST /api/nearby/message sends real AEAD encrypted message verified by Node B
	subB := nodeB.Subscribe()
	defer nodeB.Unsubscribe(subB)
	msgReq := httptest.NewRequest(http.MethodPost, "/api/nearby/message",
		strings.NewReader(fmt.Sprintf(`{"peer_id":%q,"message":"hello nearby wifi aead"}`, idB.NodeID())))
	msgRR := httptest.NewRecorder()
	h.ServeHTTP(msgRR, msgReq)
	if msgRR.Code != http.StatusOK {
		t.Fatalf("POST /api/nearby/message expected 200, got %d: %s", msgRR.Code, msgRR.Body.String())
	}

	select {
	case evt := <-subB:
		if evt.Content != "hello nearby wifi aead" {
			t.Fatalf("unexpected decrypted content: %q", evt.Content)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for Node B to decrypt /api/nearby/message payload")
	}

	// 7. POST /api/nearby/scan + GET /api/nearby/p2p-queue
	scanReq := httptest.NewRequest(http.MethodPost, "/api/nearby/scan", nil)
	scanRR := httptest.NewRecorder()
	h.ServeHTTP(scanRR, scanReq)
	if scanRR.Code != http.StatusOK {
		t.Fatalf("POST /api/nearby/scan expected 200, got %d", scanRR.Code)
	}
	qReq := httptest.NewRequest(http.MethodGet, "/api/nearby/p2p-queue", nil)
	qRR := httptest.NewRecorder()
	h.ServeHTTP(qRR, qReq)
	if qRR.Code != http.StatusOK || !strings.Contains(qRR.Body.String(), `"scan_requested":true`) {
		t.Fatalf("expected scan_requested=true in p2p-queue, got %d: %s", qRR.Code, qRR.Body.String())
	}
}

func TestChatsSnippetDropAndMeshStateToggle(t *testing.T) {
	portA := getFreeUDPPort(t)
	portB := getFreeUDPPort(t)

	idA, err := identity.Generate("Vortex-A")
	if err != nil {
		t.Fatal(err)
	}
	idB, err := identity.Generate("Vortex-B")
	if err != nil {
		t.Fatal(err)
	}

	nodeA, err := mesh.NewNode(idA, portA)
	if err != nil {
		t.Fatal(err)
	}
	nodeA.SetGuard(onion.NewGuardWithRate(1000))
	if err := nodeA.Start(); err != nil {
		t.Fatal(err)
	}
	defer nodeA.Stop()

	nodeB, err := mesh.NewNode(idB, portB)
	if err != nil {
		t.Fatal(err)
	}
	nodeB.SetGuard(onion.NewGuardWithRate(1000))
	if err := nodeB.Start(); err != nil {
		t.Fatal(err)
	}
	defer nodeB.Stop()

	srvA := NewServer(nodeA, "127.0.0.1:19083")
	defer srvA.Stop()
	srvB := NewServer(nodeB, "127.0.0.1:19084")
	defer srvB.Stop()
	hA := srvA.Handler()
	hB := srvB.Handler()

	// 1. /api/status exposes v1.7.0 safety_number and mesh_active
	stRR := httptest.NewRecorder()
	hA.ServeHTTP(stRR, httptest.NewRequest(http.MethodGet, "/api/status", nil))
	if stRR.Code != http.StatusOK {
		t.Fatalf("GET /api/status expected 200, got %d", stRR.Code)
	}
	var stBody map[string]interface{}
	if err := json.Unmarshal(stRR.Body.Bytes(), &stBody); err != nil {
		t.Fatal(err)
	}
	if stBody["version"] != "1.7.0" || stBody["mesh_active"] != true {
		t.Fatalf("unexpected v1.7.0 status fields: %+v", stBody)
	}
	if sas, _ := stBody["safety_number"].(string); len(strings.Fields(sas)) != 4 {
		t.Fatalf("invalid safety_number in /api/status: %q", sas)
	}

	// 2. /api/mesh/state toggles mesh active off and back on
	offRR := httptest.NewRecorder()
	hA.ServeHTTP(offRR, httptest.NewRequest(http.MethodPost, "/api/mesh/state", strings.NewReader(`{"active":false}`)))
	if offRR.Code != http.StatusOK || !strings.Contains(offRR.Body.String(), `"mesh_active":false`) {
		t.Fatalf("expected mesh_active:false, got %d: %s", offRR.Code, offRR.Body.String())
	}
	onRR := httptest.NewRecorder()
	hA.ServeHTTP(onRR, httptest.NewRequest(http.MethodPost, "/api/mesh/state", strings.NewReader(`{"active":true}`)))
	if onRR.Code != http.StatusOK || !strings.Contains(onRR.Body.String(), `"mesh_active":true`) {
		t.Fatalf("expected mesh_active:true, got %d: %s", onRR.Code, onRR.Body.String())
	}

	// 3. Inject Node B as verified nearby peer on Node A and send an Encrypted Snippet Drop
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

	sendPayload := fmt.Sprintf(`{"peer_id":%q,"kind":"snippet","label":"Wi-Fi Creds","message":"SSID=Sovereign\nPASS=42069-AEAD"}`, idB.NodeID())
	sendRR := httptest.NewRecorder()
	hA.ServeHTTP(sendRR, httptest.NewRequest(http.MethodPost, "/api/chats/send", strings.NewReader(sendPayload)))
	if sendRR.Code != http.StatusOK {
		t.Fatalf("POST /api/chats/send expected 200, got %d: %s", sendRR.Code, sendRR.Body.String())
	}

	// 4. Poll Node B's /api/chats until decrypted snippet arrives with unread=1
	var gotSnippet bool
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		bRR := httptest.NewRecorder()
		hB.ServeHTTP(bRR, httptest.NewRequest(http.MethodGet, "/api/chats", nil))
		var resp struct {
			TotalUnread int          `json:"total_unread"`
			Threads     []ChatThread `json:"threads"`
		}
		if err := json.Unmarshal(bRR.Body.Bytes(), &resp); err == nil && len(resp.Threads) > 0 {
			th := resp.Threads[0]
			if resp.TotalUnread == 1 && len(th.Messages) > 0 && th.Messages[0].Kind == "snippet" && th.Messages[0].Label == "Wi-Fi Creds" && th.Messages[0].AEADVerified {
				gotSnippet = true
				break
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !gotSnippet {
		t.Fatalf("Node B did not receive and persist decrypted AEAD snippet drop")
	}

	// 5. Mark thread read on Node B
	readRR := httptest.NewRecorder()
	hB.ServeHTTP(readRR, httptest.NewRequest(http.MethodPost, "/api/chats/read", strings.NewReader(fmt.Sprintf(`{"peer_id":%q}`, idA.NodeID()))))
	if readRR.Code != http.StatusOK || !strings.Contains(readRR.Body.String(), `"total_unread":0`) {
		t.Fatalf("expected total_unread:0 after /api/chats/read, got %d: %s", readRR.Code, readRR.Body.String())
	}
}

func TestAndroidHostNetEndpoint(t *testing.T) {
	t.Setenv("ZOTHNET_ANDROID_MODE", "1")
	discovery.ResetHostNetInfo()
	defer discovery.ResetHostNetInfo()

	port := getFreeUDPPort(t)
	id, err := identity.Generate("Apex-Net")
	if err != nil {
		t.Fatal(err)
	}
	node, err := mesh.NewNode(id, port)
	if err != nil {
		t.Fatal(err)
	}
	if err := node.Start(); err != nil {
		t.Fatal(err)
	}
	defer node.Stop()

	srv := NewServer(node, "127.0.0.1:19085")
	defer srv.Stop()
	h := srv.Handler()

	// Push Android ConnectivityManager LinkProperties via POST /api/nearby/host-net
	postRR := httptest.NewRecorder()
	h.ServeHTTP(postRR, httptest.NewRequest(http.MethodPost, "/api/nearby/host-net",
		strings.NewReader(`{"local_ips":["10.77.0.15","192.168.49.1"],"broadcasts":["10.77.0.255","192.168.49.255"],"source":"android-connectivity-manager"}`)))
	if postRR.Code != http.StatusOK {
		t.Fatalf("POST /api/nearby/host-net expected 200, got %d: %s", postRR.Code, postRR.Body.String())
	}
	if !strings.Contains(postRR.Body.String(), `"android_mode":true`) || !strings.Contains(postRR.Body.String(), `"10.77.0.15"`) {
		t.Fatalf("unexpected host-net response: %s", postRR.Body.String())
	}

	// Verify /api/status exposes android_netlink_safe=true and injected local_ips
	stRR := httptest.NewRecorder()
	h.ServeHTTP(stRR, httptest.NewRequest(http.MethodGet, "/api/status", nil))
	if stRR.Code != http.StatusOK {
		t.Fatalf("GET /api/status expected 200, got %d", stRR.Code)
	}
	var st map[string]interface{}
	if err := json.Unmarshal(stRR.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st["android_netlink_safe"] != true || st["version"] != "1.7.0" {
		t.Fatalf("expected android_netlink_safe=true & version=1.7.0, got %+v", st)
	}
	ips, _ := st["local_ips"].([]interface{})
	if len(ips) != 2 || ips[0] != "10.77.0.15" || ips[1] != "192.168.49.1" {
		t.Fatalf("expected Android injected local_ips in /api/status, got %+v", ips)
	}
}

func TestNearbyRoomBroadcastAndSignedInviteTrustPinning(t *testing.T) {
	portA := getFreeUDPPort(t)
	portB := getFreeUDPPort(t)

	idA, err := identity.Generate("Shadow-Alpha")
	if err != nil {
		t.Fatal(err)
	}
	idB, err := identity.Generate("Cipher-Bravo")
	if err != nil {
		t.Fatal(err)
	}

	nodeA, err := mesh.NewNode(idA, portA)
	if err != nil {
		t.Fatal(err)
	}
	nodeA.SetGuard(onion.NewGuardWithRate(1000))
	if err := nodeA.Start(); err != nil {
		t.Fatal(err)
	}
	defer nodeA.Stop()

	nodeB, err := mesh.NewNode(idB, portB)
	if err != nil {
		t.Fatal(err)
	}
	nodeB.SetGuard(onion.NewGuardWithRate(1000))
	if err := nodeB.Start(); err != nil {
		t.Fatal(err)
	}
	defer nodeB.Stop()

	srvA := NewServer(nodeA, "127.0.0.1:19086")
	defer srvA.Stop()
	srvB := NewServer(nodeB, "127.0.0.1:19087")
	defer srvB.Stop()
	hA := srvA.Handler()
	hB := srvB.Handler()

	// 1. Node B generates a compact Ed25519-signed invite URI via GET /api/invite
	invRR := httptest.NewRecorder()
	hB.ServeHTTP(invRR, httptest.NewRequest(http.MethodGet, "/api/invite", nil))
	if invRR.Code != http.StatusOK {
		t.Fatalf("GET /api/invite expected 200, got %d: %s", invRR.Code, invRR.Body.String())
	}
	var invBody struct {
		InviteURI string `json:"invite_uri"`
		Alias     string `json:"alias"`
	}
	if err := json.Unmarshal(invRR.Body.Bytes(), &invBody); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(invBody.InviteURI, "zothnet://peer?") {
		t.Fatalf("unexpected invite URI: %q", invBody.InviteURI)
	}

	// 2. Tampered invite URI MUST be rejected by POST /api/invite/import
	tamperedURI := strings.Replace(invBody.InviteURI, "Cipher-Bravo", "Evil-Spoof", 1)
	badImpRR := httptest.NewRecorder()
	hA.ServeHTTP(badImpRR, httptest.NewRequest(http.MethodPost, "/api/invite/import",
		strings.NewReader(fmt.Sprintf(`{"invite_uri":%q}`, tamperedURI))))
	if badImpRR.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on tampered invite, got %d: %s", badImpRR.Code, badImpRR.Body.String())
	}

	// 3. Valid invite URI MUST pin Node B as cryptographically trusted on Node A
	goodImpRR := httptest.NewRecorder()
	hA.ServeHTTP(goodImpRR, httptest.NewRequest(http.MethodPost, "/api/invite/import",
		strings.NewReader(fmt.Sprintf(`{"invite_uri":%q}`, invBody.InviteURI))))
	if goodImpRR.Code != http.StatusOK || !strings.Contains(goodImpRR.Body.String(), `"trusted":true`) {
		t.Fatalf("expected 200 trusted_pinned, got %d: %s", goodImpRR.Code, goodImpRR.Body.String())
	}

	// Verify Node B appears in Node A's /api/nearby with trusted:true
	nearRR := httptest.NewRecorder()
	hA.ServeHTTP(nearRR, httptest.NewRequest(http.MethodGet, "/api/nearby", nil))
	var nearSnap discovery.NearbySnapshot
	if err := json.Unmarshal(nearRR.Body.Bytes(), &nearSnap); err != nil {
		t.Fatal(err)
	}
	foundTrusted := false
	for _, p := range nearSnap.Peers {
		if p.BoxPubHex == idB.BoxPubHex && p.Trusted {
			foundTrusted = true
			break
		}
	}
	if !foundTrusted {
		t.Fatalf("expected pinned Node B with trusted=true in /api/nearby: %+v", nearSnap.Peers)
	}

	// 4. Link Node A -> Node B on loopback portB so room broadcast delivers deterministically
	if err := nodeA.ConnectManual(fmt.Sprintf("127.0.0.1:%d", portB)); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)

	// 5. Node B broadcasts an AEAD-encrypted + Ed25519-signed Nearby Room message
	sendRR := httptest.NewRecorder()
	hB.ServeHTTP(sendRR, httptest.NewRequest(http.MethodPost, "/api/room/send",
		strings.NewReader(`{"message":"Mesh room online off-grid!"}`)))
	if sendRR.Code != http.StatusOK {
		t.Fatalf("POST /api/room/send expected 200, got %d: %s", sendRR.Code, sendRR.Body.String())
	}

	// 6. Poll Node A's GET /api/room until decrypted, Ed25519-verified, and Trusted-badged message arrives!
	var gotRoomMsg bool
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		rmRR := httptest.NewRecorder()
		hA.ServeHTTP(rmRR, httptest.NewRequest(http.MethodGet, "/api/room", nil))
		var snap mesh.RoomSnapshot
		if err := json.Unmarshal(rmRR.Body.Bytes(), &snap); err == nil {
			for _, m := range snap.Messages {
				if m.Dir == "in" && m.Content == "Mesh room online off-grid!" && m.AEADVerified && m.SigVerified && m.Trusted && m.FrameBytes == onion.PacketSize {
					gotRoomMsg = true
					break
				}
			}
		}
		if gotRoomMsg {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !gotRoomMsg {
		t.Fatalf("Node A did not receive AEAD+Ed25519 verified & trusted nearby room broadcast from Node B")
	}
}

func TestEncryptedFileDropAPIsAndTrustPin(t *testing.T) {
	portA := getFreeUDPPort(t)
	portB := getFreeUDPPort(t)

	idA, err := identity.Generate("Vault-Alpha")
	if err != nil {
		t.Fatal(err)
	}
	idB, err := identity.Generate("Relay-Bravo")
	if err != nil {
		t.Fatal(err)
	}

	nodeA, err := mesh.NewNode(idA, portA)
	if err != nil {
		t.Fatal(err)
	}
	if err := nodeA.Start(); err != nil {
		t.Fatal(err)
	}
	defer nodeA.Stop()

	nodeB, err := mesh.NewNode(idB, portB)
	if err != nil {
		t.Fatal(err)
	}
	if err := nodeB.Start(); err != nil {
		t.Fatal(err)
	}
	defer nodeB.Stop()

	srvA := NewServer(nodeA, "127.0.0.1:19088")
	defer srvA.Stop()
	srvB := NewServer(nodeB, "127.0.0.1:19089")
	defer srvB.Stop()
	hA := srvA.Handler()
	hB := srvB.Handler()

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

	// 1. Pin trust via POST /api/nearby/trust
	trustRR := httptest.NewRecorder()
	hA.ServeHTTP(trustRR, httptest.NewRequest(http.MethodPost, "/api/nearby/trust",
		strings.NewReader(fmt.Sprintf(`{"peer_id":%q}`, idB.NodeID()))))
	if trustRR.Code != http.StatusOK || !strings.Contains(trustRR.Body.String(), `"trusted":true`) {
		t.Fatalf("POST /api/nearby/trust failed: %d %s", trustRR.Code, trustRR.Body.String())
	}

	// 2. Send DM encrypted file drop via multipart POST /api/files/send
	dmPayload := []byte(strings.Repeat("ZothNet-Encrypted-Chunk-Verification-Payload-1234567890\n", 80))
	wantDMSum := sha256.Sum256(dmPayload)
	wantDMHex := hex.EncodeToString(wantDMSum[:])

	var mpBuf bytes.Buffer
	mpWriter := multipart.NewWriter(&mpBuf)
	_ = mpWriter.WriteField("scope", "dm")
	_ = mpWriter.WriteField("peer_id", idB.NodeID())
	fw, err := mpWriter.CreateFormFile("file", "field-report.txt")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write(dmPayload)
	_ = mpWriter.Close()

	sendReq := httptest.NewRequest(http.MethodPost, "/api/files/send", &mpBuf)
	sendReq.Header.Set("Content-Type", mpWriter.FormDataContentType())
	sendRR := httptest.NewRecorder()
	hA.ServeHTTP(sendRR, sendReq)
	if sendRR.Code != http.StatusOK {
		t.Fatalf("POST /api/files/send multipart expected 200, got %d: %s", sendRR.Code, sendRR.Body.String())
	}
	var sendResp struct {
		Status string              `json:"status"`
		File   mesh.FileDropRecord `json:"file"`
	}
	if err := json.Unmarshal(sendRR.Body.Bytes(), &sendResp); err != nil {
		t.Fatal(err)
	}
	if sendResp.File.ID == "" || sendResp.File.SHA256 != wantDMHex {
		t.Fatalf("unexpected file drop response: %+v", sendResp)
	}

	// 3. Poll Node B's GET /api/files until SHA-256 verified file arrives, then download it!
	var receivedID string
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		listRR := httptest.NewRecorder()
		hB.ServeHTTP(listRR, httptest.NewRequest(http.MethodGet, "/api/files?scope=dm", nil))
		var snap mesh.FileDropSnapshot
		if err := json.Unmarshal(listRR.Body.Bytes(), &snap); err == nil {
			for _, f := range snap.Files {
				if f.ID == sendResp.File.ID && f.Status == "verified" && f.SHA256Verified && f.SHA256 == wantDMHex {
					receivedID = f.ID
					break
				}
			}
		}
		if receivedID != "" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if receivedID == "" {
		t.Fatalf("Node B did not receive verified DM file via GET /api/files")
	}

	dlRR := httptest.NewRecorder()
	hB.ServeHTTP(dlRR, httptest.NewRequest(http.MethodGet, "/api/files/download?id="+receivedID, nil))
	if dlRR.Code != http.StatusOK {
		t.Fatalf("GET /api/files/download expected 200, got %d: %s", dlRR.Code, dlRR.Body.String())
	}
	if !bytes.Equal(dlRR.Body.Bytes(), dmPayload) {
		t.Fatalf("downloaded file content mismatch (%d vs %d bytes)", dlRR.Body.Len(), len(dmPayload))
	}
	if dlRR.Header().Get("X-File-SHA256") != wantDMHex {
		t.Fatalf("expected X-File-SHA256=%s, got %s", wantDMHex, dlRR.Header().Get("X-File-SHA256"))
	}

	// 4. Send Room encrypted file drop via JSON POST /api/files/send
	if err := nodeA.ConnectManual(fmt.Sprintf("127.0.0.1:%d", portB)); err != nil {
		t.Fatal(err)
	}
	time.Sleep(120 * time.Millisecond)

	roomPayload := []byte("Encrypted room attachment — zero cloud relay")
	roomBody := fmt.Sprintf(`{"scope":"room","file_name":"room-note.txt","mime_type":"text/plain","data_b64":%q}`,
		base64.StdEncoding.EncodeToString(roomPayload))
	roomSendRR := httptest.NewRecorder()
	hA.ServeHTTP(roomSendRR, httptest.NewRequest(http.MethodPost, "/api/files/send", strings.NewReader(roomBody)))
	if roomSendRR.Code != http.StatusOK {
		t.Fatalf("POST /api/files/send room expected 200, got %d: %s", roomSendRR.Code, roomSendRR.Body.String())
	}
	var roomSendResp struct {
		File mesh.FileDropRecord `json:"file"`
	}
	_ = json.Unmarshal(roomSendRR.Body.Bytes(), &roomSendResp)

	var gotRoomFile bool
	deadline = time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		dlRoomRR := httptest.NewRecorder()
		hB.ServeHTTP(dlRoomRR, httptest.NewRequest(http.MethodGet, "/api/files/download?id="+roomSendResp.File.ID, nil))
		if dlRoomRR.Code == http.StatusOK && bytes.Equal(dlRoomRR.Body.Bytes(), roomPayload) {
			gotRoomFile = true
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !gotRoomFile {
		t.Fatalf("Node B did not receive and download verified Room file drop %s", roomSendResp.File.ID)
	}
}
