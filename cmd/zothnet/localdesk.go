package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const localDeskOrigin = "http://127.0.0.1:9900"

func deskFlags(args []string) (bool, error) {
	jsonOut := false
	for _, arg := range args {
		if arg == "--json" {
			jsonOut = true
			continue
		}
		return false, fmt.Errorf("unknown option %q", arg)
	}
	return jsonOut, nil
}

func fetchLocalDesk(origin, path string) ([]byte, error) {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	client := http.Client{
		Timeout: 2 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.Get(origin + path)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("desk returned %d", resp.StatusCode)
	}
	return body, nil
}

func formatDeskJSON(body []byte) string {
	var buf bytes.Buffer
	if err := json.Indent(&buf, body, "", "  "); err != nil {
		return string(body)
	}
	return buf.String()
}

func summarizeNearby(body []byte) string {
	var snap struct {
		Count          int `json:"count"`
		VerifiedCount  int `json:"verified_count"`
		ConnectedCount int `json:"connected_count"`
		Peers          []struct {
			Alias     string `json:"alias"`
			ShortID   string `json:"short_id"`
			Endpoint  string `json:"endpoint"`
			Transport string `json:"transport"`
			Verified  bool   `json:"crypto_verified"`
		} `json:"peers"`
	}
	if err := json.Unmarshal(body, &snap); err != nil {
		return string(body)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Nearby peers: %d  verified: %d  connected: %d\n", snap.Count, snap.VerifiedCount, snap.ConnectedCount)
	if len(snap.Peers) == 0 {
		b.WriteString("No signed nearby beacons on this desk.\n")
		return b.String()
	}
	for _, peer := range snap.Peers {
		mark := "wait"
		if peer.Verified {
			mark = "verified"
		}
		alias := peer.Alias
		if alias == "" {
			alias = peer.ShortID
		}
		fmt.Fprintf(&b, "  • %s  %s  %s  [%s]\n", alias, peer.Transport, peer.Endpoint, mark)
	}
	return b.String()
}

func summarizeRoom(body []byte) string {
	var snap struct {
		Room                string `json:"room"`
		Count               int    `json:"count"`
		Fingerprint         string `json:"room_key_fingerprint"`
		VerifiedReceived    uint64 `json:"verified_received"`
		HasCustomPassphrase bool   `json:"has_custom_passphrase"`
	}
	if err := json.Unmarshal(body, &snap); err != nil {
		return string(body)
	}
	pass := "default room key"
	if snap.HasCustomPassphrase {
		pass = "custom passphrase set"
	}
	return fmt.Sprintf("Room #%s  messages: %d  verified in: %d  key: %s  (%s)\n",
		snap.Room, snap.Count, snap.VerifiedReceived, snap.Fingerprint, pass)
}

func summarizeFiles(body []byte) string {
	var snap struct {
		Count            int    `json:"count"`
		MaxBytes         int    `json:"max_bytes"`
		VerifiedReceived uint64 `json:"verified_received"`
		Files            []struct {
			FileName string `json:"file_name"`
			Scope    string `json:"scope"`
			Status   string `json:"status"`
			Size     int    `json:"size"`
			Short    string `json:"sha256_short"`
		} `json:"files"`
	}
	if err := json.Unmarshal(body, &snap); err != nil {
		return string(body)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "File drops: %d  verified in: %d  max: %d bytes\n", snap.Count, snap.VerifiedReceived, snap.MaxBytes)
	if len(snap.Files) == 0 {
		b.WriteString("No encrypted drops on this desk.\n")
		return b.String()
	}
	for _, file := range snap.Files {
		fmt.Fprintf(&b, "  • %s  %s  %s  %d bytes  %s\n", file.FileName, file.Scope, file.Status, file.Size, file.Short)
	}
	return b.String()
}
