package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchLocalDeskReadsLoopbackJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/nearby" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"count":1,"verified_count":1,"connected_count":0,"peers":[{"alias":"pixel","transport":"lan_udp","endpoint":"192.168.1.20:42069","crypto_verified":true}]}`))
	}))
	defer srv.Close()

	body, err := fetchLocalDesk(srv.URL, "/api/nearby")
	if err != nil {
		t.Fatal(err)
	}
	text := summarizeNearby(body)
	if !strings.Contains(text, "pixel") || !strings.Contains(text, "verified") {
		t.Fatalf("summary = %q", text)
	}
}

func TestFetchLocalDeskRefusesRedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://example.invalid/secret", http.StatusFound)
	}))
	defer srv.Close()

	if _, err := fetchLocalDesk(srv.URL, "/api/room"); err == nil {
		t.Fatal("redirect was followed")
	}
}

func TestDeskSummariesStayOnPublicFields(t *testing.T) {
	room := summarizeRoom([]byte(`{"room":"nearby","count":2,"room_key_fingerprint":"ab12","verified_received":2,"has_custom_passphrase":true,"passphrase":"hidden-value"}`))
	if strings.Contains(room, "hidden-value") || !strings.Contains(room, "custom passphrase set") {
		t.Fatalf("room summary leaked or dropped state: %q", room)
	}
	files := summarizeFiles([]byte(`{"count":1,"max_bytes":4194304,"verified_received":1,"files":[{"file_name":"note.txt","scope":"room","status":"verified","size":12,"sha256_short":"abcd"}]}`))
	if !strings.Contains(files, "note.txt") || !strings.Contains(files, "abcd") {
		t.Fatalf("files summary = %q", files)
	}
}

func TestDeskFlagsRejectsWrites(t *testing.T) {
	if _, err := deskFlags([]string{"send", "hello"}); err == nil {
		t.Fatal("write-shaped arg was accepted")
	}
	ok, err := deskFlags([]string{"--json"})
	if err != nil || !ok {
		t.Fatalf("json flag: ok=%v err=%v", ok, err)
	}
}
