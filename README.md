<div align="center">

![ZothNet Hero Banner](docs/assets/images/zothnet_hero_banner.svg)

# ZothNet v1.7.0 — Sovereign Darknet Overlay Mesh & Multi-Circuit Sphinx Mixnet

<p>Zero-DNS, zero-cloud Go mesh daemon with Sphinx onion routing, pinned entry guards, SOCKS5 proxy, feeless Vaelor L1 DAG, and 11 sandboxed ZothApps.</p>

[![Version](https://img.shields.io/badge/version-v1.7.0-B8860B?style=flat-square)](https://github.com/1nc0gn30/zothnet)
[![License](https://img.shields.io/badge/license-MIT-38BDF8?style=flat-square)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.26+-00ADD8?style=flat-square)](go.mod)
[![Platforms](https://img.shields.io/badge/platform-linux%20%7C%20windows%20%7C%20macos%20%7C%20android-7928CA?style=flat-square)](https://zothnet.nullai.tech/#downloads)

| Wire MTU | Circuit modes | Built-in apps | MCP tools |
|---|---|---|---|
| 1,280 B Sphinx frames | 3-hop / 5-hop / direct | 11 sandboxed ZothApps | 15 over stdio JSON-RPC |

</div>

---

## What It Does

ZothNet compiles to a single Go binary (`cmd/zothnet`) backed by twelve packages (`pkg/*`) with an embedded web workstation on loopback `http://127.0.0.1:9900`, an optional hardened Electron/Chromium shell (`cmd/zothnet-browser`, `electron/`), an optional loopback RFC 1928 SOCKS5 onion proxy (`--socks5`), and a stdio Model Context Protocol JSON-RPC server (`zothnet mcp`, `protocolVersion: "2024-11-05"`).

The dashboard follows Google Material 3 expressive tokens (dark baseline, dynamic shield states) with zero inline `onclick` handlers and delegated `data-action` controls.

Version 1.7.0 adds nearby discovery when the wider mesh does not answer, rooms, and chunked file drop between peers. The workstation reports that version from `/api/status`. The public showcase is [zoth-tech.netlify.app/net](https://zoth-tech.netlify.app/net).

---

## 30-Second Quickstart

Requires **Go 1.26+** (stdlib plus `golang.org/x/crypto`, `golang.org/x/sys`).

```bash
make build          # -> ./bin/zothnet
./bin/zothnet run --port 42069 --web 127.0.0.1:9900 --socks5 127.0.0.1:19281
```

```bash
zothnet status                       # daemon + identity status (add --json for JSON)
zothnet circuits status              # pinned guard, primary and isolated circuits
curl --socks5-hostname 127.0.0.1:19281 http://portal.zoth/api/status
```

Open the workstation at `http://127.0.0.1:9900` and the ZML IDE at `https://zothnet.nullai.tech/zml/`.

---

## System Architecture

<div align="center">

![ZothNet Architecture Blueprint](docs/assets/images/zothnet_architecture_blueprint.svg)

</div>

```mermaid
flowchart TD
    subgraph Client["Layer 1: Local Surfaces (Loopback Only)"]
        CLI["CLI & Braille TUI<br/>zothnet run | monitor | circuits | zns | ledger | cas"]
        WEB["Embedded Web Workstation<br/>127.0.0.1:9900 (CSRF Gate + Dynamic Shield CSP)"]
        SOCKS["RFC 1928 SOCKS5 Proxy<br/>--socks5 127.0.0.1:19281 (DNS-Leak Guard)"]
        MCP["MCP JSON-RPC Stdio Server<br/>15 Agent Tools (zothnet mcp)"]
    end

    subgraph Onion["Layer 2: Multi-Circuit Sphinx Mixnet (pkg/onion)"]
        CKT["CircuitManager<br/>3-Hop / 5-Hop / Direct · Pinned Entry Guard (60d)"]
        ISO["Per-Domain Stream Isolation<br/>Dedicated Circuit + Ephemeral X25519 per Host"]
        PT["Pluggable Transports<br/>ChaCha-OBFS4 · TLS 1.3 Mimic · QUIC-Noise · Direct UDP"]
        CHAFF["Cover-Traffic Chaff Shaper<br/>1,280B Dummy Cells (Off / Low / Stealth / Max)"]
    end

    subgraph Services["Layer 3: Sovereign Protocol Services"]
        APPS["11 Sandboxed ZothApps & ZML Compiler<br/>pkg/apps (Standard / Safer / Safest 0-JS)"]
        ZNS["ZNS .zoth Name Registry<br/>Ed25519 Signed Records + #names GossipSub"]
        DAG["Vaelor L1 Account-Lattice DAG<br/>Feeless $0.00 Async Settlement (pkg/ledger)"]
        CAS["CAS Merkle BlockStore & Swarm<br/>1,200B Chunks · Parallel Scheduler c=6 (pkg/storage)"]
    end

    subgraph Transport["Layer 4: Mesh Overlay & NAT Traversal"]
        MESH["1,280B Constant-MTU UDP Mesh<br/>GossipSub D=6 · ZASF 1,024-Slot Ring Buffer"]
        DHT["Kademlia DHT (256 Buckets, k=20, alpha=3)<br/>RFC 5389 STUN + LAN UDP :42069 Beacons"]
    end

    Client --> Onion
    Client --> Services
    Onion --> Transport
    Services --> Transport
```

---

## CLI & API

| Area | Command / endpoint | Notes |
|---|---|---|
| Daemon | `zothnet run --port 42069 --web 127.0.0.1:9900 --socks5 127.0.0.1:19281` | `--port` mesh UDP; `--web` loopback dashboard or `none`; `--socks5` loopback proxy; also `--alias`, `--key`, `--connect` |
| Monitor | `zothnet monitor` | Braille telemetry TUI (offline reads report daemon state) |
| Identity | `zothnet id [--json]` · `zothnet status [--json]` · `zothnet peers [--json]` | Ed25519/X25519 passport at `~/.zothnet/identity.json` |
| Circuits | `zothnet circuits status` · `new-identity` · `isolate <domain>` · `config --hops 5hop --shield safest --transport tls-1.3-mimic --chaff max` | Hop modes `standard-3hop`, `paranoid-5hop`, `lan-direct` |
| Mesh I/O | `zothnet send <zoth:pubkey_or_#topic> "msg"` · `zothnet broadcast "msg"` | `POST /api/send`, `POST /api/broadcast`, `GET /api/topics` |
| Nearby desk | `zothnet nearby` · `zothnet room` · `zothnet files` | Read-only loopback views of `GET /api/nearby`, `GET /api/room`, and `GET /api/files`. Add `--json` for the payload. These commands do not send a message or a file. |
| Apps | `zothnet apps list` · `apps compile app.zml app.html` · `apps save <slug> --zml/--html --name --desc` | Served at `/apps/<slug>/`; `GET /api/apps`, `POST /api/apps/save`, `POST /api/apps/delete` |
| Names | `zothnet zns lookup portal.zoth` · `zothnet zns register mynode.zoth zoth://welcome` | `GET /api/resolve?domain=` · `POST /api/names` |
| Ledger | `zothnet ledger balance` · `faucet [amount]` · `transfer <addr> <amt> [memo]` · `history` | `/api/ledger/{account,faucet,send,history,dag}` |
| Storage | `zothnet cas stats` · `cas put <file>` · `cas get <cid> <out>` | `/api/blocks/{put,get,manifest,stats,publish,swarm/fetch}` |
| Agents | `zothnet mcp` | 15 Model Context Protocol tools over stdio JSON-RPC |
| Status | `GET /api/status` · `GET /api/peers` · `GET /api/circuits` · `GET /api/events` | SSE stream at `/api/events`; DHT at `/api/dht`; search at `/api/search` |
| Auth | `POST /api/auth/{challenge,sign,verify}` · `POST /api/identity/{rotate,set-alias}` | `ZOTHNET_AUTH_V1`, 5-minute window, 60 s future-skew bound |

MCP tools: `zothnet_status`, `zothnet_peers`, `zothnet_send_message`, `zothnet_gossip_publish`, `zothnet_vaelor_balance`, `zothnet_vaelor_transfer`, `zothnet_vaelor_faucet`, `zothnet_zns_resolve`, `zothnet_zns_register`, `zothnet_cas_publish`, `zothnet_cas_fetch`, `zothnet_circuits`, `zothnet_new_identity`, `zothnet_isolate_domain`, `zothnet_circuit_config`.

---

<details>
<summary><strong>Multi-Circuit Sphinx Mixnet (<code>pkg/onion</code>)</strong></summary>

| Mechanism | Implementation | Concrete invariant |
|---|---|---|
| **Packet framing** | `pkg/onion/packet.go` (`PacketSize = 1280`) | Every UDP wire frame is padded with `crypto/rand` bytes to exactly **1,280 bytes** (IPv6 minimum MTU), removing packet-size side channels. |
| **Layered AEAD** | X25519 ECDH + ChaCha20-Poly1305 | Per-hop ephemeral keypair with domain-separated SHA-256 subkeys (`ZOTH_ONION_HDR_V1:` and `ZOTH_ONION_PAY_V1:`) so header and payload never reuse a `(key, nonce)` pair. |
| **Hop topologies** | `standard-3hop` · `paranoid-5hop` · `lan-direct` | Switchable live via `/api/circuits/config`, dashboard command panel, CLI (`zothnet circuits config --hops 5hop`), or MCP. Each circuit records Sphinx wrap/peel timing (`sphinx_wrap_us`, `sphinx_peel_us`). |
| **Pinned entry guard** | `~/.zothnet/pinned_guard.json` | Persists the entry guard for **60 days** across restarts and across **New Identity** rotations to limit guard-discovery correlation. |
| **Per-domain stream isolation** | `CircuitManager.IsolateDomain(host)` | Each destination hostname / `.zoth` domain receives its own circuit with independent mix/exit relays and fresh ephemeral X25519 keys. |
| **Atomic new identity** | `POST /api/circuits/new-identity` | Tears down active circuits, clears per-domain isolation mappings, rotates ephemeral session X25519 keys, increments `identity_epoch`, and rebuilds a fresh primary circuit while keeping the pinned entry guard. |
| **Cover-traffic chaff** | `CircuitManager.chaffLoop()` | Emits 1,280 B padded dummy cells wrapped in the active pluggable transport: `off` (0/min), `low` (6/min Poisson), `stealth` (30/min Poisson, default), `max` (120/min constant 500 ms). |
| **Security shield** | `standard` · `safer` · `safest` (0-JS) | Enforced at HTTP and DOM layers: `/apps/` responses adjust `Content-Security-Policy` (`script-src 'none'; object-src 'none'; media-src 'none'` in `safest`) and the dashboard strips `allow-scripts` from ZothApp `<iframe>` sandboxes. |
| **Inbound guard** | `pkg/onion/guard.go` | Per-IP token-bucket flood limiter (60 pkt/s default, 60 s ban backoff) plus 5-minute SHA-256 frame anti-replay cache. |

### Pluggable transports (`WrapTransportFrame` / `UnwrapTransportFrame`)

Obfuscated profiles strip the plaintext `ZOTH` (`0x5A 0x4F 0x54 0x48`) magic bytes before touching the wire (verified by `VerifyNoMagicLeak`):

| Profile | Wire format | Overhead | Purpose |
|---|---|---|---|
| `chacha-obfs4` *(default)* | `[4B random salt][12B nonce][AEAD(1280B pkt, aad=salt)]` | +32 B (1,312 B) | Uniform random wire entropy with no magic bytes or protocol markers. |
| `tls-1.3-mimic` | `[0x17 0x03 0x03][uint16 len][12B nonce][AEAD(1280B pkt, aad=hdr)]` | +33 B (1,313 B) | RFC 8446 TLS 1.3 Application Data record framing. |
| `quic-noise` | `[0x43][8B CID][4B pktNum][12B nonce][AEAD(1280B pkt, aad=hdr)]` | +41 B (1,321 B) | RFC 9000 QUIC v1 short-header UDP framing. |
| `direct-udp` | Raw 1,280 B Sphinx frame | +0 B (1,280 B) | Low-overhead local LAN / ad-hoc mesh transport. |

</details>

<details>
<summary><strong>Local RFC 1928 SOCKS5 Onion Proxy (<code>pkg/onion/socks5.go</code>)</strong></summary>

Start the optional loopback proxy alongside the daemon:

```bash
zothnet run --port 42069 --web 127.0.0.1:9900 --socks5 127.0.0.1:19281
```

Test `.zoth` resolution without touching OS DNS:

```bash
curl --socks5-hostname 127.0.0.1:19281 http://portal.zoth/api/status
```

Proxy invariants:

- **Loopback-only bind guard**: `NewSOCKS5Proxy` rejects non-loopback addresses (`0.0.0.0`, LAN IPs).
- **Zero-OS-DNS `.zoth` resolution**: trailing FQDN dots (`vault.zoth.`) are stripped before matching; registered `.zoth` names route through the local ZNS gateway (`ZothGatewayAddr`), and unregistered `.zoth` names return RFC 1928 `0x04 Host Unreachable` without falling back to OS DNS.
- **DNS-leak guard**: blocks ports `53` (DNS), `5353` (mDNS), `853` (DoT), and `.local` / `.lan` / `.home.arpa` suffixes with `0x02 Connection Not Allowed`, incrementing `blocked_dns_leaks`.
- **Per-domain circuit isolation**: every SOCKS5 `CONNECT` binds a dedicated circuit via `CircuitManager.IsolateDomain(targetHost)`.
- **Active tunnel teardown**: `SOCKS5Proxy.Stop()` tracks and closes active client and upstream sockets so shutdown does not hang on long-lived streams.

</details>

<details>
<summary><strong>Core protocol subsystems</strong></summary>

| Package | Subsystem | Concrete parameters |
|---|---|---|
| `pkg/identity` | Cryptographic passport and alias handling | Ed25519 (signing) + X25519 (encryption) persisted with `0600` perms at `~/.zothnet/identity.json`. Hardware/OS keywords (`pixel`, `laptop`, `macbook`, etc.) map to randomized stealth aliases. |
| `pkg/mesh` | GossipSub + ZASF store-and-forward | Bounded degree `D=6` topic forwarding with Ed25519 signature verification; preallocated `1,024`-slot ZASF ring buffer (`1.34 MB`) with Kirsch-Mitzenmacher Bloom deduplication, 24 h TTL, and baseband pacing (`16` burst / `8 ms`). |
| `pkg/discovery` | Kademlia DHT + STUN + LAN beacons | 256-bit XOR routing table (`k=20`, parallel iterative lookup `alpha=3`), RFC 5389 STUN reflexive WAN detection (`stun.cloudflare.com:3478`, `stun.l.google.com:19302`), and UDP `:42069` LAN broadcast beacons. |
| `pkg/ledger` | Vaelor L1 account-lattice DAG | Per-account asynchronous hash chain (`GENESIS`, `SEND`, `RECEIVE`, `FAUCET`) signed with Ed25519; strict balance conservation, `$0.00` fees, instant local frontier finality. |
| `pkg/storage` | Content-addressed BlockStore and swarm | `1,200 B` max blocks (`zoth:blk:<sha256>`), Merkle manifests (`zoth:cid:<sha256>`), strict 64-hex CID validation blocking path traversal, parallel swarm fetch scheduler (`c=6`, 3 retries, SHA-256 verification per chunk). |
| `pkg/names` | ZNS name service | Ed25519-signed `.zoth` records gossiped over `#names` with 14 genesis routes (`portal.zoth`, `store.zoth`, `drive.zoth`, `radio.zoth`, `chat.zoth`, `wallet.zoth`, `board.zoth`, `notes.zoth`, `academy.zoth`, `dht.zoth`, `search.zoth`, `studio.zoth`, `keys.zoth`, `names.zoth`). |
| `pkg/apps` | Sandboxed ZothApps and ZML compiler | 11 built-in apps served under `/apps/<slug>/` with `filepath.Abs` containment checks, `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, and Security Shield CSP. Native Go ZML compiler (`pkg/apps/zml.go`). |
| `pkg/auth` | Ambient device auth | Challenge/response (`ZOTHNET_AUTH_V1`) signed with the node Ed25519 key (5-minute validity window, 60 s future-skew bound). |
| `pkg/web` | Embedded workstation and control plane | Default loopback bind `127.0.0.1:9900`, `ReadHeaderTimeout: 10s`, CSRF origin gate rejecting cross-origin writes (`403`), loopback-only CORS reflection, `1 MiB` JSON body cap, `RemoteAddr`-based IP rate limiter (`60 req/s`, `120` burst), zero inline `onclick` handlers. |

</details>

<details>
<summary><strong>Built-in ZothApps (11)</strong></summary>

Every node seeds 11 sandboxed applications reachable via `zoth://<slug>` or `http://127.0.0.1:9900/apps/<slug>/`:

| Slug | Application | Backing packages |
|---|---|---|
| `welcome` | **ZothNet Sovereign Portal** | `pkg/mesh`, `pkg/discovery`, ZothSDK `postMessage` bridge |
| `ghost-notes` | **Ghost Notes Vault** | Local scratchpad with instant wipe |
| `mesh-board` | **Mesh Bulletin Board** | GossipSub `#general`, `#dev`, `#trade` + Ed25519 signatures |
| `storefront` | **Sovereign Storefront** | Ambient device auth + Vaelor DAG / Stripe coffee rail |
| `zoth-drive` | **ZothDrive Vault** | `pkg/storage` 1,200 B CAS chunked vault and Merkle swarm |
| `zoth-radio` | **ZothRadio Darknet Synth** | Generative WebAudio synthesizer and visualizer |
| `zoth-chat` | **ZothChat E2EE Messenger** | `pkg/onion` multi-hop Sphinx messaging + burn timers |
| `zoth-wallet` | **ZothWallet and DAG Explorer** | `pkg/ledger` Vaelor account-lattice explorer |
| `names` | **ZNS Sovereign Name Service** | `pkg/names` `.zoth` domain registrar and directory |
| `zoth-vault` | **ZothVault Sovereign Vault** | Client-side WebCrypto AES-256-GCM / PBKDF2 vault |
| `zoth-pub` | **ZothPub Sovereign Press** | Ed25519-signed Markdown publishing + CAS seeding |

</details>

<details>
<summary><strong>Build, test and verification</strong></summary>

```bash
# Static analysis, race-detector test suite, and host build
go vet ./...
go test -race -count=1 ./...
make build          # -> ./bin/zothnet
make desktop        # -> ./bin/zothnet-desktop
make cross-compile  # -> Linux amd64, Android arm64/armv7, Windows/macOS desktop

# Guardrail test suite (Go tests, CLI help, templates, delegation, loopback bind)
pytest -v tests/test_zothnet_guardrails.py

# Headless browser verification against an ephemeral instance
./bin/zothnet run --port 48440 --web 127.0.0.1:18440 --socks5 127.0.0.1:19440 &
ZOTHNET_URL=http://127.0.0.1:18440/ node scripts/verify_headless.mjs
```

</details>

<details>
<summary><strong>Security and operational scope</strong></summary>

- **Control plane isolation**: the HTTP dashboard and SOCKS5 proxy bind loopback (`127.0.0.1`) by default. Cross-origin state-changing HTTP requests receive `403 Forbidden`; CORS reflects loopback origins only.
- **No plaintext magic leakage on obfuscated transports**: `chacha-obfs4`, `tls-1.3-mimic`, and `quic-noise` wrap the full 1,280 B Sphinx frame inside authenticated ChaCha20-Poly1305 ciphertext.
- **Mesh vs. clearnet egress**: `.zoth` traffic resolves strictly via local ZNS plus mesh gateway with zero OS DNS fallback. Non-`.zoth` clearnet TCP connections through the local SOCKS5 proxy track per-domain circuit isolation and block DNS leaks (`53`/`5353`/`853`/`.local`/`.lan`/`.home.arpa`), while exiting over the host TCP stack unless routed through a dedicated external exit relay.
- **Fallback relays**: when a node has fewer than 3 or 5 live UDP mesh peers connected, `CircuitManager` supplements the circuit graph with local verification relays so Sphinx 1,280 B wrap/peel timing and circuit isolation remain testable offline; once live peers connect via UDP `:42069` or DHT, live peers are prioritized by score.

</details>

<details>
<summary><strong>Motion highlights</strong></summary>

Inline previews and 60 fps MP4 clips with procedural audio (−14 LUFS):

| Subsystem | Preview | Video asset |
|---|---|---|
| **Sphinx Mixnet (1,280 B constant MTU)** | <img src="docs/assets/videos/highlight1_mixnet.gif" width="220" alt="Sphinx Mixnet" /> | [Watch MP4](https://zothnet.nullai.tech/assets/videos/highlight1_mixnet.mp4) |
| **Vaelor L1 Account-Lattice DAG** | <img src="docs/assets/videos/highlight2_dag.gif" width="220" alt="Vaelor DAG" /> | [Watch MP4](https://zothnet.nullai.tech/assets/videos/highlight2_dag.mp4) |
| **ZML Declarative App Runtime** | <img src="docs/assets/videos/highlight3_zml.gif" width="220" alt="ZML Engine" /> | [Watch MP4](https://zothnet.nullai.tech/assets/videos/highlight3_zml.mp4) |
| **3D Mixnet Topology and Kademlia DHT** | <img src="docs/assets/videos/highlight4_globe.gif" width="220" alt="3D Globe and DHT" /> | [Watch MP4](https://zothnet.nullai.tech/assets/videos/highlight4_globe.mp4) |
| **CLI Braille Radar Monitor** | <img src="docs/assets/videos/highlight5_tui.gif" width="220" alt="CLI Monitor" /> | [Watch MP4](https://zothnet.nullai.tech/assets/videos/highlight5_tui.mp4) |

</details>

<details>
<summary><strong>Install, downloads, and open-access guarantee</strong></summary>

One-line installers (hosted at [`zothnet.nullai.tech/#downloads`](https://zothnet.nullai.tech/#downloads) with `SHA256SUMS.txt`):

```bash
# Linux & macOS
curl -fsSL https://zothnet.nullai.tech/install.sh | bash

# Windows PowerShell
irm https://zothnet.nullai.tech/install.ps1 | iex
```

Every binary, APK, CLI subcommand, MCP tool, and ZothApp in ZothNet is **100% free and unlocked by default** — zero paywalls, zero license keys, zero telemetry.

Optional support:

- ☕ **Buy Us a Coffee (Stripe)**: [buy.stripe.com/3cIfZg27PdKo2D64Ocfw40X](https://buy.stripe.com/3cIfZg27PdKo2D64Ocfw40X)
- 🪙 **Solana Tip Address**: `GG2eQbVh8ut1BK6j1A2tz7pSySdLpD38BgyEhGcxdXoK` (`solana:GG2eQbVh8ut1BK6j1A2tz7pSySdLpD38BgyEhGcxdXoK`)

</details>

---

## Attribution

Licensed under **MIT**. Engineered by **Neal Frazier Tech** ([@1nc0gn30](https://github.com/1nc0gn30)) with the [NullAI Platform](https://nullai.tech).

- **Repository**: [github.com/1nc0gn30/zothnet](https://github.com/1nc0gn30/zothnet)
- **Web Hub**: [https://zothnet.nullai.tech](https://zothnet.nullai.tech)
- **ZML IDE and Spec**: [https://zothnet.nullai.tech/zml/](https://zothnet.nullai.tech/zml/)

## Sovereign Surfaces

**What it does.** ZothNet — Zero-DNS P2P darknet mesh with 3-hop/5-hop Sphinx 1,280 B multi-circuit onion routing, pinned entry guards, per-domain stream isolation, pluggable transports, cover-traffic chaff, RFC 1928 SOCKS5 onion proxy, feeless Vaelor L1 DAG, Kademlia DHT, CAS parallel swarm, and 11 sandboxed ZothApps.

**Category.** Swarm and Core · **Version.** 1.7.0 · **Execution type.** `local_cli`

**Architecture and ports.** Assigned loopback HTTP `localPort` **9900** (`http://127.0.0.1:9900`), UDP mesh `:42069`, optional loopback SOCKS5 (`--socks5 127.0.0.1:19281`).

**ZothOS CLI usage.**

```bash
zothnet --help     # exit 0
zothnet --json     # exit 0
zothnet circuits status
```

**Zoth Studio route.** https://zoth.nullai.tech/tools/zothnet
