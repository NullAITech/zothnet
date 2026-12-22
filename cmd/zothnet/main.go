package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/1nc0gn30/zothnet/pkg/apps"
	"github.com/1nc0gn30/zothnet/pkg/identity"
	"github.com/1nc0gn30/zothnet/pkg/mcp"
	"github.com/1nc0gn30/zothnet/pkg/mesh"
	"github.com/1nc0gn30/zothnet/pkg/onion"
	"github.com/1nc0gn30/zothnet/pkg/web"
)

const version = "1.7.0"

// ANSI Color and Styling Codes (Uncommon Web Terminal Palette)
const (
	ansiReset      = "\033[0m"
	ansiBold       = "\033[1m"
	ansiDim        = "\033[2m"
	ansiGold       = "\033[38;2;184;134;11m"
	ansiGoldBright = "\033[38;2;212;175;55m"
	ansiGreen      = "\033[38;2;14;131;69m"
	ansiCyan       = "\033[38;2;0;229;255m"
	ansiGray       = "\033[38;2;110;104;94m"
	ansiClear      = "\033[H\033[2J"
)

func isTTY() bool {
	fileInfo, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fileInfo.Mode() & os.ModeCharDevice) != 0
}

func printBanner() {
	if isTTY() {
		fmt.Printf(`%s
  ███████╗ ██████╗ ████████╗██╗  ██╗███╗   ██╗███████╗████████╗
  ╚══███╔╝██╔═══██╗╚══██╔══╝██║  ██║████╗  ██║██╔════╝╚══██╔══╝
    ███╔╝ ██║   ██║   ██║   ███████║██╔██╗ ██║█████╗     ██║   
   ███╔╝  ██║   ██║   ██║   ██╔══██║██║╚██╗██║██╔══╝     ██║   
  ███████╗╚██████╔╝   ██║   ██║  ██║██║ ╚████║███████╗   ██║   
  ╚══════╝ ╚═════╝    ╚═╝   ╚═╝  ╚═╝╚═╝  ╚═══╝╚══════╝   ╚═╝   %s
    %sSovereign Darknet Mesh • Zero-Cloud • Sphinx Mixnet • v%s%s
`, ansiGoldBright, ansiReset, ansiGold, version, ansiReset)
	} else {
		banner := `
  ███████╗ ██████╗ ████████╗██╗  ██╗███╗   ██╗███████╗████████╗
  ╚══███╔╝██╔═══██╗╚══██╔══╝██║  ██║████╗  ██║██╔════╝╚══██╔══╝
    ███╔╝ ██║   ██║   ██║   ███████║██╔██╗ ██║█████╗     ██║   
   ███╔╝  ██║   ██║   ██║   ██╔══██║██║╚██╗██║██╔══╝     ██║   
  ███████╗╚██████╔╝   ██║   ██║  ██║██║ ╚████║███████╗   ██║   
  ╚══════╝ ╚═════╝    ╚═╝   ╚═╝  ╚═╝╚═╝  ╚═══╝╚══════╝   ╚═╝   
    Sovereign Darknet Mesh • Zero-Cloud • Sphinx Mixnet • v%s
`
		fmt.Printf(banner, version)
	}
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "id":
			isJSON := hasFlag("--json")
			runID(isJSON)
			return
		case "status":
			isJSON := hasFlag("--json")
			runStatus(isJSON)
			return
		case "monitor", "top", "tui":
			runMonitor()
			return
		case "peers", "peer":
			isJSON := hasFlag("--json")
			runPeers(isJSON)
			return
		case "send":
			runSend(os.Args[2:])
			return
		case "broadcast":
			runBroadcast(os.Args[2:])
			return
		case "apps", "app":
			runApps(os.Args[2:])
			return
		case "zns":
			runZNS(os.Args[2:])
			return
		case "ledger":
			runLedger(os.Args[2:])
			return
		case "cas":
			runCAS(os.Args[2:])
			return
		case "circuits", "circuit", "onion":
			runCircuits(os.Args[2:])
			return
		case "nearby":
			runDeskCommand("/api/nearby", os.Args[2:], summarizeNearby)
			return
		case "room":
			runDeskCommand("/api/room", os.Args[2:], summarizeRoom)
			return
		case "files":
			runDeskCommand("/api/files", os.Args[2:], summarizeFiles)
			return
		case "mcp":
			runMCP()
			return
		case "--json":
			runStatus(true)
			return
		case "version", "--version", "-v":
			fmt.Printf("ZothNet v%s (Engineered by NullAI Platform • @1nc0gn30)\n", version)
			return
		case "help", "--help", "-h":
			printHelp()
			return
		}
	}

	runDaemon()
}

func runDeskCommand(path string, args []string, summarize func([]byte) string) {
	jsonOut, err := deskFlags(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[!] %v\n", err)
		fmt.Fprintln(os.Stderr, "    Read-only desk commands: nearby, room, files. Add --json for the raw payload.")
		os.Exit(2)
	}
	body, err := fetchLocalDesk(localDeskOrigin, path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "[!] Error: ZothNet desk is offline. Run 'zothnet run' first.")
		os.Exit(1)
	}
	if jsonOut {
		fmt.Println(formatDeskJSON(body))
		return
	}
	fmt.Print(summarize(body))
}

func hasFlag(flagName string) bool {
	for _, arg := range os.Args {
		if arg == flagName {
			return true
		}
	}
	return false
}

func runID(isJSON bool) {
	home, _ := os.UserHomeDir()
	idPath := filepath.Join(home, ".zothnet", "identity.json")
	id, err := identity.LoadOrGenerate(idPath, "")
	if err != nil {
		log.Fatalf("Failed to load identity: %v", err)
	}

	if isJSON {
		data, _ := json.MarshalIndent(map[string]interface{}{
			"tool":          "zothnet",
			"version":       version,
			"alias":         id.Alias,
			"node_address":  id.NodeID(),
			"short_id":      id.ShortID(),
			"fingerprint":   id.Fingerprint(),
			"box_pubkey":    id.BoxPubHex,
			"sign_pubkey":   id.SignPubHex,
			"identity_file": idPath,
		}, "", "  ")
		fmt.Println(string(data))
		return
	}

	if isTTY() {
		fmt.Printf(`%s╭──────────────────────────────────────────────────────────╮%s
│  %s◈ ZOTHNET SOVEREIGN NODE PASSPORT%s                     │
├──────────────────────────────────────────────────────────┤
│ %sAlias:%s         %-45s │
│ %sNode ID:%s       %-45s │
│ %sShort ID:%s      %-45s │
│ %sFingerprint:%s   %-45s │
│ %sBox Pubkey:%s    %-45s │
│ %sSign Pubkey:%s   %-45s │
│ %sIdentity Path:%s %-45s │
╰──────────────────────────────────────────────────────────╯
`, ansiGold, ansiReset, ansiBold, ansiReset,
			ansiGold, ansiReset, id.Alias,
			ansiGold, ansiReset, id.NodeID(),
			ansiGold, ansiReset, id.ShortID(),
			ansiGold, ansiReset, id.Fingerprint(),
			ansiGold, ansiReset, id.BoxPubHex,
			ansiGold, ansiReset, id.SignPubHex,
			ansiGold, ansiReset, idPath)
	} else {
		fmt.Println("==================================================")
		fmt.Println("           ZOTHNET SOVEREIGN NODE IDENTITY        ")
		fmt.Println("==================================================")
		fmt.Printf("Alias:       %s\n", id.Alias)
		fmt.Printf("Node Address:%s\n", id.NodeID())
		fmt.Printf("Short ID:    %s\n", id.ShortID())
		fmt.Printf("Fingerprint: %s\n", id.Fingerprint())
		fmt.Printf("Box Pubkey:  %s\n", id.BoxPubHex)
		fmt.Printf("Sign Pubkey: %s\n", id.SignPubHex)
		fmt.Printf("Identity File: %s\n", idPath)
		fmt.Println("==================================================")
	}
}

func runStatus(isJSON bool) {
	client := http.Client{Timeout: 500 * time.Millisecond}
	resp, err := client.Get("http://127.0.0.1:9900/api/status")
	if err == nil && resp.StatusCode == http.StatusOK {
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err == nil {
			if isJSON {
				var parsed map[string]interface{}
				if err := json.Unmarshal(body, &parsed); err == nil {
					parsed["version"] = version
					parsed["daemon_running"] = true
					out, _ := json.MarshalIndent(parsed, "", "  ")
					fmt.Println(string(out))
					return
				}
				fmt.Println(string(body))
				return
			}
			if isTTY() {
				var status struct {
					PeerCount      int    `json:"peer_count"`
					PublicEndpoint string `json:"public_endpoint"`
					Stats          struct {
						PacketsSent int64 `json:"packets_sent"`
						PacketsRecv int64 `json:"packets_received"`
						BytesSent   int64 `json:"bytes_sent"`
						BytesRecv   int64 `json:"bytes_received"`
					} `json:"stats"`
				}
				_ = json.Unmarshal(body, &status)
				fmt.Printf(`%s╭──────────────────────────────────────────────────────────╮%s
│  %s◈ ZOTHNET LIVE DAEMON STATUS [ONLINE]                 %s│
│  Pulse: %s⣿⣷⣯⣟⡿⢿⣻⣽%s • Port: :9900 • Wire: 1,280B          │
├──────────────────────────────────────────────────────────┤
│ %sReflexive WAN:%s   %-43s │
│ %sConnected Peers:%s%-43d │
│ %sPackets Routed:%s %d sent (%d bytes) / %d recv           │
╰──────────────────────────────────────────────────────────╯
`, ansiGold, ansiReset, ansiGreen, ansiReset,
					ansiGoldBright, ansiReset,
					ansiGold, ansiReset, status.PublicEndpoint,
					ansiGold, ansiReset, status.PeerCount,
					ansiGold, ansiReset, status.Stats.PacketsSent, status.Stats.BytesSent, status.Stats.PacketsRecv)
				return
			}
			fmt.Println("==================================================")
			fmt.Println("           ZOTHNET LIVE DAEMON STATUS             ")
			fmt.Println("==================================================")
			fmt.Println(string(body))
			return
		}
	}

	// Daemon not reachable - report offline identity
	home, _ := os.UserHomeDir()
	idPath := filepath.Join(home, ".zothnet", "identity.json")
	id, err := identity.LoadOrGenerate(idPath, "")
	if err != nil {
		log.Fatalf("Failed to load identity: %v", err)
	}

	if isJSON {
		data, _ := json.MarshalIndent(map[string]interface{}{
			"tool":           "zothnet",
			"version":        version,
			"daemon_running": false,
			"status":         "offline (daemon not listening on :9900)",
			"alias":          id.Alias,
			"node_address":   id.NodeID(),
			"short_id":       id.ShortID(),
			"fingerprint":    id.Fingerprint(),
			"box_pubkey":     id.BoxPubHex,
			"sign_pubkey":    id.SignPubHex,
			"protocols": []string{
				"Sphinx 1280B Multi-Circuit Mixnet (3-Hop / 5-Hop / Direct)",
				"Persistent Pinned Entry Guard & Per-Domain Stream Isolation",
				"Pluggable Transports (ChaCha-OBFS4 / TLS 1.3 Mimic / QUIC Noise)",
				"Adaptive Poisson & Constant Cover-Traffic Chaff Shaper",
				"RFC 1928 Loopback SOCKS5 Onion Proxy with DNS-Leak Guard",
				"Vaelor Feeless L1 DAG Account Lattice",
				"Kademlia DHT 256-Bit XOR Routing",
				"RFC 5389 STUN Reflexive WAN Mapping",
				"BitTorrent-Style CAS Parallel Swarm",
				"ZNS Sovereign Name Service",
			},
		}, "", "  ")
		fmt.Println(string(data))
		return
	}

	fmt.Println("==================================================")
	fmt.Println("           ZOTHNET OFFLINE NODE STATUS            ")
	fmt.Println("==================================================")
	fmt.Println("Daemon:      Offline (Run 'zothnet run' or 'systemctl --user start zothnet')")
	fmt.Printf("Alias:       %s\n", id.Alias)
	fmt.Printf("Node Address:%s\n", id.NodeID())
	fmt.Printf("Short ID:    %s\n", id.ShortID())
	fmt.Printf("Fingerprint: %s\n", id.Fingerprint())
	fmt.Println("==================================================")
}

// runMonitor runs an interactive, real-time terminal telemetry dashboard (Uncommon Web TUI)
func runMonitor() {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	brailleFrames := []string{
		"⣿⣷⣯⣟⡿⢿⣻⣽",
		"⣾⣽⣻⢿⡿⣟⣯⣿",
		"⣟⣯⣿⣷⣽⣻⢿⡿",
		"⢿⡿⣟⣯⣿⣷⣽⣻",
		"⣻⢿⡿⣟⣯⣿⣷⣽",
	}
	frameIdx := 0

	ticker := time.NewTicker(750 * time.Millisecond)
	defer ticker.Stop()

	client := http.Client{Timeout: 500 * time.Millisecond}

	// Render loop
	render := func() {
		wave := brailleFrames[frameIdx%len(brailleFrames)]
		frameIdx++

		resp, err := client.Get("http://127.0.0.1:9900/api/status")
		if err != nil || resp.StatusCode != http.StatusOK {
			fmt.Print(ansiClear)
			fmt.Printf(`%s╭──────────────────────────────────────────────────────────────────────────╮%s
│  %s◈ ZOTHNET MESH MONITOR // SOVEREIGN WORKSTATION%s                       │
│  Pulse: %s%s%s  •  Status: %sOFFLINE (Waiting for daemon on :9900)%s           │
╰──────────────────────────────────────────────────────────────────────────╯%s
Run 'zothnet run' in another terminal to activate the mesh daemon.
Press Ctrl+C to exit monitor.
`, ansiGold, ansiReset, ansiBold, ansiReset, ansiGoldBright, wave, ansiReset, ansiGray, ansiReset, ansiReset)
			return
		}
		defer resp.Body.Close()

		var status struct {
			PeerCount int `json:"peer_count"`
			Peers     []struct {
				ID        string  `json:"id"`
				Alias     string  `json:"alias"`
				Endpoint  string  `json:"endpoint"`
				LatencyMS float64 `json:"latency_ms"`
				IsActive  bool    `json:"is_active"`
			} `json:"peers"`
			PublicEndpoint string `json:"public_endpoint"`
			Stats          struct {
				PacketsSent int64 `json:"packets_sent"`
				PacketsRecv int64 `json:"packets_received"`
				BytesSent   int64 `json:"bytes_sent"`
				BytesRecv   int64 `json:"bytes_received"`
			} `json:"stats"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&status)

		// Check ledger
		bal := 0.0
		lResp, lErr := client.Get("http://127.0.0.1:9900/api/ledger/account")
		if lErr == nil && lResp.StatusCode == http.StatusOK {
			defer lResp.Body.Close()
			var lAcc map[string]interface{}
			if err := json.NewDecoder(lResp.Body).Decode(&lAcc); err == nil {
				if b, ok := lAcc["balance"].(float64); ok {
					bal = b
				}
			}
		}

		fmt.Print(ansiClear)
		fmt.Printf(`%s╭──────────────────────────────────────────────────────────────────────────╮%s
│  %s◈ ZOTHNET MESH MONITOR // 60FPS SUB-PIXEL TELEMETRY%s                   │
│  Waveform: %s%s%s  •  Wire MTU: 1,280B  •  HTTP: http://127.0.0.1:9900  │
╰──────────────────────────────────────────────────────────────────────────╯%s

%s╭── SOVEREIGN MESH TELEMETRY ──────────╮ ╭── SPHINX 1,280B ONION MIXNET ─────╮%s
│ %sConnected Peers:%s  %-18d │ │ %sPackets Sent:%s   %-19d │
│ %sReflexive WAN:%s    %-18s │ │ %sPackets Recv:%s   %-19d │
│ %sDiscovery Port:%s   UDP :42069         │ │ %sWire Overhead:%s  0%% Meta Leakage      │
╰──────────────────────────────────────╯ ╰───────────────────────────────────╯

%s╭── VAELOR L1 DAG LATTICE ─────────────╮ ╭── PROTOCOL INVARIANTS ────────────╮%s
│ %sBalance:%s          %7.2f ◈ VLR      │ │ %sGas Fees:%s       $0.00 Gas Forever     │
│ %sSettlement:%s       Sub-20ms Finality  │ │ %sRouting:%s        Kademlia 256-Bit XOR  │
│ %sConsensus:%s        Account Lattice    │ │ %sPrivacy:%s        3-Hop Mixnet          │
╰──────────────────────────────────────╯ ╰───────────────────────────────────╯

%sPEER MESH TOPOLOGY:%s
┌───┬──────────────────┬───────────────────────┬───────────┬─────────────┐
│ # │ PEER ALIAS       │ ENDPOINT              │ LATENCY   │ STATUS      │
├───┼──────────────────┼───────────────────────┼───────────┼─────────────┤
`, ansiGold, ansiReset, ansiBold, ansiReset, ansiGoldBright, wave, ansiReset, ansiReset,
			ansiGold, ansiReset,
			ansiGold, ansiReset, status.PeerCount,
			ansiGold, ansiReset, status.Stats.PacketsSent,
			ansiGold, ansiReset, status.PublicEndpoint,
			ansiGold, ansiReset, status.Stats.PacketsRecv,
			ansiGold, ansiReset,
			ansiGold, ansiReset,
			ansiGold, ansiReset,
			ansiGold, ansiReset, bal,
			ansiGold, ansiReset,
			ansiGold, ansiReset,
			ansiGold, ansiReset,
			ansiGold, ansiReset,
			ansiGold, ansiReset,
			ansiBold, ansiReset)

		if len(status.Peers) == 0 {
			fmt.Printf("│ - │ %-16s │ %-21s │ %-9s │ %-11s │\n", "Listening for peers", "0.0.0.0:42069", "--", "STANDBY")
		} else {
			for i, p := range status.Peers {
				statTxt := "ONLINE"
				if !p.IsActive {
					statTxt = "INACTIVE"
				}
				fmt.Printf("│ %d │ %-16s │ %-21s │ %6.1fms  │ %s%-11s%s │\n",
					i+1, p.Alias, p.Endpoint, p.LatencyMS, ansiGreen, statTxt, ansiReset)
			}
		}
		fmt.Printf("└───┴──────────────────┴───────────────────────┴───────────┴─────────────┘\n")
		fmt.Printf("%s[Live Monitor Active • Press Ctrl+C to Exit]%s\n", ansiGray, ansiReset)
	}

	render()

	for {
		select {
		case <-sigChan:
			fmt.Print("\n[!] Exiting ZothNet monitor...\n")
			return
		case <-ticker.C:
			render()
		}
	}
}

func runPeers(isJSON bool) {
	client := http.Client{Timeout: 1 * time.Second}
	resp, err := client.Get("http://127.0.0.1:9900/api/status")
	if err != nil || resp.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, "[!] Error: ZothNet daemon is offline. Run 'zothnet run' first.")
		os.Exit(1)
	}
	defer resp.Body.Close()

	var status struct {
		PeerCount int `json:"peer_count"`
		Peers     []struct {
			ID        string  `json:"id"`
			Alias     string  `json:"alias"`
			Endpoint  string  `json:"endpoint"`
			LatencyMS float64 `json:"latency_ms"`
			IsActive  bool    `json:"is_active"`
		} `json:"peers"`
		PublicEndpoint string `json:"public_endpoint"`
		Stats          struct {
			PacketsSent int64 `json:"packets_sent"`
			PacketsRecv int64 `json:"packets_received"`
			BytesSent   int64 `json:"bytes_sent"`
			BytesRecv   int64 `json:"bytes_received"`
		} `json:"stats"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		fmt.Fprintf(os.Stderr, "[!] Error parsing status JSON: %v\n", err)
		os.Exit(1)
	}

	if isJSON {
		out, _ := json.MarshalIndent(status, "", "  ")
		fmt.Println(string(out))
		return
	}

	if isTTY() {
		fmt.Printf(`%s╭──────────────────────────────────────────────────────────╮%s
│  %s◈ ZOTHNET ACTIVE PEER MESH TELEMETRY                  %s│
│  Pulse: %s⣿⣷⣯⣟⡿⢿⣻⣽%s • STUN Reflexive WAN: %s       │
├──────────────────────────────────────────────────────────┤
│ Connected Peers:%s %-41d %s│
│ Traffic Routed: %s %d pkts (%d B) sent / %d pkts recv    %s│
╰──────────────────────────────────────────────────────────╯
`, ansiGold, ansiReset, ansiBold, ansiReset,
			ansiGoldBright, ansiReset, status.PublicEndpoint,
			ansiGold, status.PeerCount, ansiReset,
			ansiGold, status.Stats.PacketsSent, status.Stats.BytesSent, status.Stats.PacketsRecv, ansiReset)

		if len(status.Peers) == 0 {
			fmt.Println("No remote peers paired. P2P discovery listening on UDP :42069.")
		} else {
			fmt.Printf("┌───┬──────────────────┬───────────────────────┬───────────┬─────────────┐\n")
			fmt.Printf("│ # │ PEER ALIAS       │ ENDPOINT              │ LATENCY   │ ID          │\n")
			fmt.Printf("├───┼──────────────────┼───────────────────────┼───────────┼─────────────┤\n")
			for i, p := range status.Peers {
				shortID := p.ID
				if len(shortID) > 11 {
					shortID = shortID[:11] + ".."
				}
				fmt.Printf("│ %d │ %-16s │ %-21s │ %6.1fms  │ %-11s │\n",
					i+1, p.Alias, p.Endpoint, p.LatencyMS, shortID)
			}
			fmt.Printf("└───┴──────────────────┴───────────────────────┴───────────┴─────────────┘\n")
		}
		return
	}

	fmt.Println("==================================================")
	fmt.Println("              ZOTHNET ACTIVE PEER MESH            ")
	fmt.Println("==================================================")
	fmt.Printf("Reflexive WAN:  %s\n", status.PublicEndpoint)
	fmt.Printf("Connected Peers:%d\n", status.PeerCount)
	fmt.Printf("Traffic Stats:  %d pkts sent (%d bytes) | %d pkts recv (%d bytes)\n",
		status.Stats.PacketsSent, status.Stats.BytesSent, status.Stats.PacketsRecv, status.Stats.BytesRecv)
	fmt.Println("--------------------------------------------------")
	if len(status.Peers) == 0 {
		fmt.Println("No remote peers currently paired. P2P discovery listening on UDP :42069.")
	} else {
		for i, p := range status.Peers {
			fmt.Printf("[%d] %-16s | %-21s | Ping: %5.1fms | %s\n", i+1, p.Alias, p.Endpoint, p.LatencyMS, p.ID)
		}
	}
	fmt.Println("==================================================")
}

func runSend(args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: zothnet send <dest_node_or_#topic> <message>")
		fmt.Println("Example: zothnet send zoth:81d5bf... 'Encrypted sovereign payload'")
		fmt.Println("         zothnet send #trade 'VLR market order'")
		os.Exit(1)
	}
	dest := args[0]
	msg := strings.Join(args[1:], " ")

	payload, _ := json.Marshal(map[string]string{
		"dest_id": dest,
		"message": msg,
	})

	client := http.Client{Timeout: 3 * time.Second}
	resp, err := client.Post("http://127.0.0.1:9900/api/send", "application/json", bytes.NewBuffer(payload))
	if err != nil || resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "[!] Failed to send message over mesh: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("[+] Local daemon accepted the send to %s\n", dest)
	fmt.Printf("    Response: %s\n", string(body))
}

func runBroadcast(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: zothnet broadcast <message>")
		os.Exit(1)
	}
	msg := strings.Join(args, " ")
	runSend([]string{"#general", msg})
}

// runApps manages ZothApps & compiles ZML applications from the CLI
func runApps(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: zothnet apps <list|save|compile> [args]")
		fmt.Println("Examples:")
		fmt.Println("  zothnet apps list")
		fmt.Println("  zothnet apps save my-store --zml store.zml")
		fmt.Println("  zothnet apps save my-store --html index.html --name 'My Store'")
		os.Exit(1)
	}

	client := http.Client{Timeout: 3 * time.Second}

	switch args[0] {
	case "list":
		resp, err := client.Get("http://127.0.0.1:9900/api/apps")
		if err != nil || resp.StatusCode != http.StatusOK {
			fmt.Fprintln(os.Stderr, "[!] ZothNet daemon offline. Reading local apps directory...")
			home, _ := os.UserHomeDir()
			appsDir := filepath.Join(home, ".zothnet", "apps")
			entries, _ := os.ReadDir(appsDir)
			fmt.Printf("Installed Sovereign Apps in %s:\n", appsDir)
			for _, e := range entries {
				if e.IsDir() {
					fmt.Printf("  • zoth://%s\n", e.Name())
				}
			}
			return
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		var results []struct {
			Slug        string `json:"slug"`
			Name        string `json:"name"`
			Description string `json:"description"`
			Author      string `json:"author"`
		}
		if err := json.Unmarshal(body, &results); err == nil && len(results) > 0 {
			fmt.Println("Installed ZothNet Decentralized Applications:")
			for _, r := range results {
				fmt.Printf("  • zoth://%-16s | %-24s | %s\n", r.Slug, r.Name, r.Description)
			}
			return
		}
		fmt.Println(string(body))

	case "save":
		if len(args) < 2 {
			fmt.Println("Usage: zothnet apps save <slug> [--zml <file> | --html <file>] [--name <name>] [--desc <desc>]")
			os.Exit(1)
		}
		slug := args[1]
		var filePath string
		var isZML bool
		appName := slug
		appDesc := "Published via ZothNet CLI"

		for i := 2; i < len(args); i++ {
			switch args[i] {
			case "--zml":
				if i+1 < len(args) {
					filePath = args[i+1]
					isZML = true
					i++
				}
			case "--html", "--file":
				if i+1 < len(args) {
					filePath = args[i+1]
					i++
				}
			case "--name":
				if i+1 < len(args) {
					appName = args[i+1]
					i++
				}
			case "--desc":
				if i+1 < len(args) {
					appDesc = args[i+1]
					i++
				}
			}
		}

		if filePath == "" {
			fmt.Fprintln(os.Stderr, "[!] Please provide --zml <file> or --html <file>")
			os.Exit(1)
		}

		rawBytes, err := os.ReadFile(filePath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[!] Failed to read file %s: %v\n", filePath, err)
			os.Exit(1)
		}
		content := string(rawBytes)

		if isZML || strings.HasSuffix(filePath, ".zml") || strings.Contains(content, "@app") || strings.Contains(content, "HEADER") {
			fmt.Println("[*] Compiling declarative ZML to CSP-hardened HTML...")
			content = apps.CompileZML(content)
		}

		payload, _ := json.Marshal(map[string]string{
			"slug":         slug,
			"name":         appName,
			"description":  appDesc,
			"html_content": content,
		})

		resp, err := client.Post("http://127.0.0.1:9900/api/apps/save", "application/json", bytes.NewBuffer(payload))
		if err != nil || resp.StatusCode != http.StatusOK {
			// Save directly to disk
			home, _ := os.UserHomeDir()
			targetDir := filepath.Join(home, ".zothnet", "apps", slug)
			_ = os.MkdirAll(targetDir, 0755)
			_ = os.WriteFile(filepath.Join(targetDir, "index.html"), []byte(content), 0644)
			fmt.Printf("[+] Saved directly to local filesystem at %s/index.html\n", targetDir)
			fmt.Printf("    Open zoth://%s in the ZothNet browser!\n", slug)
			return
		}
		defer resp.Body.Close()
		fmt.Printf("[+] Successfully published app to zoth://%s\n", slug)
		fmt.Printf("    Local URL: http://127.0.0.1:9900/apps/%s/\n", slug)

	case "compile":
		if len(args) < 2 {
			fmt.Println("Usage: zothnet apps compile <file.zml> [output.html]")
			os.Exit(1)
		}
		inPath := args[1]
		outPath := ""
		if len(args) >= 3 {
			outPath = args[2]
		}
		raw, err := os.ReadFile(inPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[!] Failed to read %s: %v\n", inPath, err)
			os.Exit(1)
		}
		compiled := apps.CompileZML(string(raw))
		if outPath != "" {
			if err := os.WriteFile(outPath, []byte(compiled), 0644); err != nil {
				fmt.Fprintf(os.Stderr, "[!] Failed to write %s: %v\n", outPath, err)
				os.Exit(1)
			}
			fmt.Printf("[+] Compiled %s -> %s (%d bytes)\n", inPath, outPath, len(compiled))
		} else {
			fmt.Println(compiled)
		}

	default:
		fmt.Println("Unknown apps command:", args[0])
		os.Exit(1)
	}
}

func runZNS(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: zothnet zns <lookup|register> [args]")
		os.Exit(1)
	}

	client := http.Client{Timeout: 3 * time.Second}

	switch args[0] {
	case "lookup", "resolve":
		if len(args) < 2 {
			fmt.Println("Usage: zothnet zns lookup <domain.zoth>")
			os.Exit(1)
		}
		domain := args[1]
		resp, err := client.Get("http://127.0.0.1:9900/api/resolve?domain=" + url.QueryEscape(domain))
		if err != nil || resp.StatusCode != http.StatusOK {
			fmt.Fprintf(os.Stderr, "[!] Domain '%s' not found or daemon offline.\n", domain)
			os.Exit(1)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		fmt.Println(string(body))

	case "register":
		if len(args) < 2 {
			fmt.Println("Usage: zothnet zns register <domain.zoth> [target_route]")
			os.Exit(1)
		}
		domain := args[1]
		route := "zoth://radar"
		if len(args) >= 3 {
			route = args[2]
		}
		payload, _ := json.Marshal(map[string]string{
			"domain":       domain,
			"target_route": route,
		})
		resp, err := client.Post("http://127.0.0.1:9900/api/names", "application/json", bytes.NewBuffer(payload))
		if err != nil || resp.StatusCode != http.StatusOK {
			fmt.Fprintf(os.Stderr, "[!] Registration for '%s' failed.\n", domain)
			os.Exit(1)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("[+] Successfully registered %s:\n%s\n", domain, string(body))

	default:
		fmt.Println("Unknown zns subcommand:", args[0])
		os.Exit(1)
	}
}

func runLedger(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: zothnet ledger <balance|faucet|transfer|history> [args]")
		os.Exit(1)
	}

	client := http.Client{Timeout: 3 * time.Second}

	switch args[0] {
	case "balance", "account":
		resp, err := client.Get("http://127.0.0.1:9900/api/ledger/account")
		if err != nil || resp.StatusCode != http.StatusOK {
			fmt.Fprintln(os.Stderr, "[!] Error: ZothNet daemon offline or ledger unavailable.")
			os.Exit(1)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		var acc map[string]interface{}
		_ = json.Unmarshal(body, &acc)
		if isTTY() {
			fmt.Printf(`%s╭──────────────────────────────────────────────────────────╮%s
│  %s◈ VAELOR L1 DAG LATTICE ACCOUNT%s                       │
├──────────────────────────────────────────────────────────┤
│ %sAccount:%s %-45v │
│ %sBalance:%s %7.2f ◈ VLR (Feeless $0.00 Gas Forever)    │
│ %sNonce:%s   %-45v │
╰──────────────────────────────────────────────────────────╯
`, ansiGold, ansiReset, ansiBold, ansiReset,
				ansiGold, ansiReset, acc["account"],
				ansiGold, ansiReset, acc["balance"],
				ansiGold, ansiReset, acc["nonce"])
			return
		}
		fmt.Printf("Account: %v\n", acc["account"])
		fmt.Printf("Balance: %.2f ◈ VLR\n", acc["balance"])
		fmt.Printf("Nonce:   %v\n", acc["nonce"])

	case "faucet":
		amount := 50.0
		if len(args) >= 2 {
			if a, err := strconv.ParseFloat(args[1], 64); err == nil {
				amount = a
			}
		}
		payload, _ := json.Marshal(map[string]float64{"amount": amount})
		resp, err := client.Post("http://127.0.0.1:9900/api/ledger/faucet", "application/json", bytes.NewBuffer(payload))
		if err != nil || resp.StatusCode != http.StatusOK {
			fmt.Fprintln(os.Stderr, "[!] Faucet claim failed.")
			os.Exit(1)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("[+] Dispensed %.2f ◈ VLR from Testnet Faucet:\n%s\n", amount, string(body))

	case "transfer", "send":
		if len(args) < 3 {
			fmt.Println("Usage: zothnet ledger transfer <recipient_addr> <amount> [memo]")
			os.Exit(1)
		}
		recipient := args[1]
		amount, err := strconv.ParseFloat(args[2], 64)
		if err != nil || amount <= 0 {
			fmt.Fprintln(os.Stderr, "[!] Invalid amount")
			os.Exit(1)
		}
		memo := "CLI Vaelor Transfer"
		if len(args) >= 4 {
			memo = strings.Join(args[3:], " ")
		}
		payload, _ := json.Marshal(map[string]interface{}{
			"recipient": recipient,
			"amount":    amount,
			"memo":      memo,
		})
		resp, err := client.Post("http://127.0.0.1:9900/api/ledger/send", "application/json", bytes.NewBuffer(payload))
		if err != nil || resp.StatusCode != http.StatusOK {
			fmt.Fprintln(os.Stderr, "[!] Vaelor transfer failed.")
			os.Exit(1)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("[+] Settled Vaelor L1 DAG Transfer:\n%s\n", string(body))

	case "history":
		resp, err := client.Get("http://127.0.0.1:9900/api/ledger/history")
		if err != nil || resp.StatusCode != http.StatusOK {
			fmt.Fprintln(os.Stderr, "[!] Failed to query ledger history.")
			os.Exit(1)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		fmt.Println(string(body))

	default:
		fmt.Println("Unknown ledger command:", args[0])
		os.Exit(1)
	}
}

func runCAS(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: zothnet cas <stats|put|get> [args]")
		os.Exit(1)
	}

	client := http.Client{Timeout: 5 * time.Second}

	switch args[0] {
	case "stats":
		resp, err := client.Get("http://127.0.0.1:9900/api/blocks/stats")
		if err != nil || resp.StatusCode != http.StatusOK {
			fmt.Fprintln(os.Stderr, "[!] Failed to get CAS stats.")
			os.Exit(1)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		fmt.Println(string(body))

	case "put":
		if len(args) < 2 {
			fmt.Println("Usage: zothnet cas put <file_path>")
			os.Exit(1)
		}
		path := args[1]
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[!] Failed to read file: %v\n", err)
			os.Exit(1)
		}
		endpoint := "http://127.0.0.1:9900/api/blocks/publish?name=" + url.QueryEscape(filepath.Base(path))
		resp, err := client.Post(endpoint, "application/octet-stream", bytes.NewBuffer(data))
		if err != nil || resp.StatusCode != http.StatusOK {
			fmt.Fprintln(os.Stderr, "[!] Failed to put into CAS.")
			os.Exit(1)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		fmt.Printf("[+] Stored %d bytes in Content-Addressed Storage:\n%s\n", len(data), string(body))

	case "get":
		if len(args) < 2 {
			fmt.Println("Usage: zothnet cas get <cid_hex> [out_file]")
			os.Exit(1)
		}
		cid := args[1]
		endpoint := "http://127.0.0.1:9900/api/blocks/get?cid=" + url.QueryEscape(cid)
		if strings.HasPrefix(cid, "zoth:cid:") {
			endpoint = "http://127.0.0.1:9900/api/blocks/swarm/fetch?root=" + url.QueryEscape(cid)
		}
		resp, err := client.Get(endpoint)
		if err != nil || resp.StatusCode != http.StatusOK {
			fmt.Fprintf(os.Stderr, "[!] Failed to fetch CID %s\n", cid)
			os.Exit(1)
		}
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		outFile := filepath.Base(cid) + ".bin"
		if len(args) >= 3 {
			outFile = args[2]
		}
		if err := os.WriteFile(outFile, data, 0644); err != nil {
			fmt.Fprintf(os.Stderr, "[!] Failed to write out file: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("[+] Retrieved %d bytes -> saved to %s\n", len(data), outFile)

	default:
		fmt.Println("Unknown cas subcommand:", args[0])
		os.Exit(1)
	}
}

func runCircuits(args []string) {
	client := http.Client{Timeout: 3 * time.Second}
	sub := "status"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub = args[0]
		args = args[1:]
	}

	switch sub {
	case "status", "list":
		resp, err := client.Get("http://127.0.0.1:9900/api/circuits")
		if err != nil || resp.StatusCode != http.StatusOK {
			fmt.Fprintln(os.Stderr, "[!] Error: ZothNet daemon offline on :9900. Run 'zothnet run' first.")
			os.Exit(1)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		fmt.Println(string(body))

	case "new-identity", "rotate":
		resp, err := client.Post("http://127.0.0.1:9900/api/circuits/new-identity", "application/json", strings.NewReader("{}"))
		if err != nil || resp.StatusCode != http.StatusOK {
			fmt.Fprintln(os.Stderr, "[!] Failed to rotate onion identity.")
			os.Exit(1)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		fmt.Println(string(body))

	case "isolate":
		if len(args) < 1 {
			fmt.Println("Usage: zothnet circuits isolate <domain>")
			os.Exit(1)
		}
		payload, _ := json.Marshal(map[string]string{"domain": args[0]})
		resp, err := client.Post("http://127.0.0.1:9900/api/circuits/isolate", "application/json", bytes.NewReader(payload))
		if err != nil || resp.StatusCode != http.StatusOK {
			fmt.Fprintf(os.Stderr, "[!] Failed to isolate domain %q.\n", args[0])
			os.Exit(1)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		fmt.Println(string(body))

	case "config":
		fs := flag.NewFlagSet("circuits config", flag.ExitOnError)
		hop := fs.String("hops", "", "Hop mode: standard-3hop, paranoid-5hop, or lan-direct")
		shield := fs.String("shield", "", "Security shield: standard, safer, or safest")
		transport := fs.String("transport", "", "Transport: chacha-obfs4, tls-1.3-mimic, quic-noise, or direct-udp")
		chaff := fs.String("chaff", "", "Chaff level: off, low, stealth, or max")
		_ = fs.Parse(args)
		payload, _ := json.Marshal(onion.UpdateConfigRequest{
			HopMode:        *hop,
			SecurityShield: *shield,
			Transport:      *transport,
			ChaffLevel:     *chaff,
		})
		resp, err := client.Post("http://127.0.0.1:9900/api/circuits/config", "application/json", bytes.NewReader(payload))
		if err != nil || resp.StatusCode != http.StatusOK {
			fmt.Fprintln(os.Stderr, "[!] Failed to update circuit configuration.")
			os.Exit(1)
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		fmt.Println(string(body))

	default:
		fmt.Println("Usage: zothnet circuits <status|new-identity|isolate <domain>|config [--hops ...] [--shield ...] [--transport ...] [--chaff ...]>")
		os.Exit(1)
	}
}

func runMCP() {
	home, _ := os.UserHomeDir()
	idPath := filepath.Join(home, ".zothnet", "identity.json")
	id, err := identity.LoadOrGenerate(idPath, "")
	if err != nil {
		log.Fatalf("Failed to initialize identity for MCP: %v", err)
	}

	server := mcp.NewServer(id, "http://127.0.0.1:9900")
	if err := server.Run(); err != nil && err != io.EOF {
		log.Fatalf("MCP Server error: %v", err)
	}
}

func runDaemon() {
	fs := flag.NewFlagSet("zothnet", flag.ExitOnError)
	port := fs.Int("port", 42069, "UDP port for mesh listen & broadcast beaconing")
	webAddr := fs.String("web", "127.0.0.1:9900", "Loopback HTTP address for web dashboard (or 'none' to disable)")
	socks5Addr := fs.String("socks5", "", "Optional loopback SOCKS5 onion proxy address (e.g. 127.0.0.1:19281)")
	alias := fs.String("alias", "", "Human-readable node nickname (default: hostname)")
	keyPath := fs.String("key", "", "Path to identity file (default: ~/.zothnet/identity.json)")
	connectPeer := fs.String("connect", "", "Optional initial remote peer to link with (IP:Port)")

	args := os.Args[1:]
	if len(args) > 0 && args[0] == "run" {
		args = args[1:]
	}
	_ = fs.Parse(args)

	printBanner()

	id, err := identity.LoadOrGenerate(*keyPath, *alias)
	if err != nil {
		log.Fatalf("[FATAL] Failed to initialize node identity: %v", err)
	}

	fmt.Printf("[+] Node Alias:       %s\n", id.Alias)
	fmt.Printf("[+] Node ID (Address):%s\n", id.NodeID())
	fmt.Printf("[+] Short ID:         %s\n", id.ShortID())
	fmt.Printf("[+] Fingerprint:      %s\n", id.Fingerprint())

	node, err := mesh.NewNode(id, *port)
	if err != nil {
		log.Fatalf("[FATAL] Failed to configure mesh node: %v", err)
	}

	if err := node.Start(); err != nil {
		log.Fatalf("[FATAL] Failed to start mesh node: %v", err)
	}
	defer node.Stop()

	_, _ = node.SubscribeTopic("general")
	_, _ = node.SubscribeTopic("dev")
	_, _ = node.SubscribeTopic("trade")

	if *connectPeer != "" {
		go func() {
			fmt.Printf("[+] Probing manual peer link: %s...\n", *connectPeer)
			if err := node.ConnectManual(*connectPeer); err != nil {
				log.Printf("[-] Failed to link with %s: %v", *connectPeer, err)
			}
		}()
	}

	var webServer *web.Server
	if *webAddr != "none" {
		webServer = web.NewServer(node, *webAddr)
		if err := webServer.Start(); err != nil {
			log.Printf("[!] Failed to launch web dashboard on %s: %v", *webAddr, err)
		} else {
			fmt.Printf("[+] Mobile Web Dashboard: http://%s\n", *webAddr)
			fmt.Printf("    Open this URL on your phone's browser (or hotspot) to view mesh & chat live!\n")
		}
		defer webServer.Stop()
	}

	if *socks5Addr != "" {
		var cktMgr *onion.CircuitManager
		if webServer != nil {
			cktMgr = webServer.CircuitManager()
		} else {
			cktMgr = onion.NewCircuitManager(onion.CircuitManagerOptions{
				LocalNodeID:    id.NodeID(),
				LocalAlias:     id.Alias,
				StartChaffLoop: true,
			})
			defer cktMgr.Close()
		}
		var resolver onion.ZothNameResolver
		if node.Names() != nil {
			resolver = onion.ZothResolverFunc(func(domain string) (string, bool) {
				rec, err := node.Names().Resolve(domain)
				if err != nil || rec == nil {
					return "", false
				}
				return rec.TargetRoute, true
			})
		}
		gatewayAddr := ""
		if *webAddr != "none" {
			gatewayAddr = *webAddr
		}
		proxy, err := onion.NewSOCKS5Proxy(onion.SOCKS5ProxyOptions{
			ListenAddr:      *socks5Addr,
			Circuits:        cktMgr,
			Resolver:        resolver,
			ZothGatewayAddr: gatewayAddr,
		})
		if err != nil {
			log.Printf("[!] Failed to configure SOCKS5 onion proxy on %s: %v", *socks5Addr, err)
		} else if err := proxy.Start(); err != nil {
			log.Printf("[!] Failed to start SOCKS5 onion proxy on %s: %v", *socks5Addr, err)
		} else {
			fmt.Printf("[+] Local SOCKS5 Onion Proxy: socks5h://%s (per-domain circuit isolation + DNS-leak guard)\n", proxy.Addr())
			if webServer != nil {
				webServer.AttachSOCKS5(proxy)
			} else {
				defer proxy.Stop()
			}
		}
	}

	fmt.Println("\n[★] ZothNet mesh node running. Press Ctrl+C to terminate.")

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n[!] Shutting down ZothNet sovereign node...")
}

func printHelp() {
	printBanner()
	help := `Usage:
  zothnet [command] [options]

Core Commands:
  run [options]      Start the ZothNet mesh node daemon (default)
  monitor, top, tui  Launch the terminal telemetry dashboard (750ms refresh)
  id [--json]        Display this node's cryptographic keys and passport
  status [--json]    Query status and live peer telemetry from local daemon
  peers [--json]     Display active peer table, latencies, and traffic stats
  nearby [--json]    List signed nearby peers on the loopback desk
  room [--json]      Show the active encrypted room name, count, and key fingerprint
  files [--json]     List encrypted file drops already on the loopback desk
  send <dest> <msg>  Hand a message to the local daemon (Sphinx when peers exist, direct AEAD otherwise)
  broadcast <msg>    Publish a message to the public #general mesh topic
  mcp                Launch Model Context Protocol (MCP) JSON-RPC stdio server
  version            Print version information
  help               Show this help message

Sovereign Applications (ZML Engine):
  apps list                           List installed decentralized applications
  apps save <slug> --zml <file.zml>   Compile and publish ZML app to mesh
  apps compile <file.zml> [out.html]  Compile declarative ZML into standalone HTML

Sovereign Ecosystem Subcommands:
  zns lookup <domain>                 Resolve a .zoth domain to node route
  zns register <domain> [route]       Claim a decentralized sovereign domain
  ledger balance                      Check local Vaelor L1 DAG balance
  ledger faucet [amount]              Claim testnet ◈ VLR faucet funds
  ledger transfer <addr> <amt> [memo] Settle instant P2P feeless DAG payment
  cas stats                           Inspect Content-Addressed Storage blocks
  cas put <file>                      Chunk and publish file to local/mesh swarm
  cas get <cid> [out_file]            Fetch and reassemble file from swarm
  circuits status                     Inspect multi-circuit mixnet, pinned guard & chaff
  circuits new-identity               Rotate ephemeral keys & scrub isolated sessions
  circuits isolate <domain>           Bind a dedicated isolated Sphinx circuit
  circuits config [flags]             Set --hops, --shield, --transport, --chaff

Daemon Options:
  --port <port>      Mesh UDP port for listening and beacons (default: 42069)
  --web <addr>       Web dashboard address, loopback only (default: 127.0.0.1:9900)
  --socks5 <addr>    Optional loopback SOCKS5 onion proxy (e.g. 127.0.0.1:19281)
  --alias <name>     Custom node nickname (e.g. "Laptop-Main", "Pixel-7")
  --key <path>       Custom identity file path (default: ~/.zothnet/identity.json)
  --connect <ip:port> Initial remote peer endpoint to probe
  --json             Format output as machine-readable JSON

Examples:
  zothnet monitor
  zothnet peers
  zothnet nearby
  zothnet room
  zothnet files
  zothnet apps save cyber-store --zml store.zml
  zothnet send zoth:81d5bf241b152eaf... "Sovereign darknet message"
  zothnet broadcast "Greetings to all nodes"
  zothnet zns lookup portal.zoth
  zothnet ledger faucet 100.0
  zothnet ledger balance
  zothnet cas put whitepaper.pdf
`
	fmt.Print(help)
}
