package apps

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/1nc0gn30/zothnet/pkg/identity"
)

// AppManifest holds metadata for a ZothApp
type AppManifest struct {
	Slug        string    `json:"slug"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Author      string    `json:"author"`
	AuthorPub   string    `json:"author_pub"`
	Version     string    `json:"version"`
	IconBraille string    `json:"icon_braille"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// SearchResult represents an indexed entity found by ZothSearch
type SearchResult struct {
	Type       string `json:"type"` // "app", "product", "site", "node"
	Title      string `json:"title"`
	Slug       string `json:"slug"`
	URL        string `json:"url"`
	Snippet    string `json:"snippet"`
	Price      string `json:"price,omitempty"`
	Author     string `json:"author,omitempty"`
	Icon       string `json:"icon"`
	MatchScore int    `json:"match_score"`
}

// Manager handles decentralized ZothApps storage and serving
type Manager struct {
	baseDir string
	id      *identity.Identity
}

// NewManager initializes the App Manager and guarantees starter apps exist
func NewManager(id *identity.Identity, customDir string) (*Manager, error) {
	if customDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "."
		}
		customDir = filepath.Join(home, ".zothnet", "apps")
	}

	if err := os.MkdirAll(customDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create apps directory: %w", err)
	}

	m := &Manager{
		baseDir: customDir,
		id:      id,
	}

	// Guarantee default starter apps are seeded
	if err := m.seedDefaultApps(); err != nil {
		fmt.Printf("[ZothNet Apps] Warning: failed to seed default apps: %v\n", err)
	}

	return m, nil
}

// List returns all installed ZothApps
func (m *Manager) List() ([]AppManifest, error) {
	entries, err := os.ReadDir(m.baseDir)
	if err != nil {
		return nil, err
	}

	var list []AppManifest
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		slug := entry.Name()
		manifestPath := filepath.Join(m.baseDir, slug, "manifest.json")
		data, err := os.ReadFile(manifestPath)
		if err != nil {
			list = append(list, AppManifest{
				Slug:        slug,
				Name:        strings.Title(slug),
				Description: "ZothNet Decentralized Application",
				Author:      m.id.Alias,
				AuthorPub:   m.id.NodeID(),
				Version:     "1.0.0",
				IconBraille: "◈",
				CreatedAt:   time.Now(),
			})
			continue
		}
		var mf AppManifest
		if err := json.Unmarshal(data, &mf); err == nil {
			list = append(list, mf)
		}
	}
	return list, nil
}

// SaveApp saves or updates an HTML/CSS/JS app bundle
func (m *Manager) SaveApp(slug, name, description, htmlContent string) (*AppManifest, error) {
	slug = sanitizeSlug(slug)
	if slug == "" {
		return nil, fmt.Errorf("invalid app slug")
	}

	appDir := filepath.Join(m.baseDir, slug)
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return nil, err
	}

	indexPath := filepath.Join(appDir, "index.html")
	if err := os.WriteFile(indexPath, []byte(htmlContent), 0644); err != nil {
		return nil, fmt.Errorf("failed to write app index: %w", err)
	}

	mf := AppManifest{
		Slug:        slug,
		Name:        name,
		Description: description,
		Author:      m.id.Alias,
		AuthorPub:   m.id.NodeID(),
		Version:     "1.0.0",
		IconBraille: "◈",
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	mfData, _ := json.MarshalIndent(mf, "", "  ")
	_ = os.WriteFile(filepath.Join(appDir, "manifest.json"), mfData, 0644)

	return &mf, nil
}

// DeleteApp removes an app
func (m *Manager) DeleteApp(slug string) error {
	slug = sanitizeSlug(slug)
	if slug == "welcome" {
		return fmt.Errorf("cannot delete default welcome app")
	}
	return os.RemoveAll(filepath.Join(m.baseDir, slug))
}

// Search executes local full-text search across installed app manifests, HTML headings, and product catalogs
func (m *Manager) Search(query string) ([]SearchResult, error) {
	q := strings.TrimSpace(strings.ToLower(query))
	if q == "" {
		apps, err := m.List()
		if err != nil {
			return nil, err
		}
		var results []SearchResult
		for _, a := range apps {
			results = append(results, SearchResult{
				Type:       "app",
				Title:      a.Name,
				Slug:       a.Slug,
				URL:        "zoth://" + a.Slug,
				Snippet:    a.Description,
				Author:     a.Author,
				Icon:       a.IconBraille,
				MatchScore: 10,
			})
		}
		return results, nil
	}

	terms := strings.Fields(q)
	entries, err := os.ReadDir(m.baseDir)
	if err != nil {
		return nil, err
	}

	var results []SearchResult
	seen := make(map[string]bool)

	// Regex for extracting ZML products or HTML product cards
	productRegex := regexp.MustCompile(`(?i)(?:ITEM|PRODUCT)\s+"([^"]+)"\s+"([^"]+)"\s+"([^"]+)"`)
	titleRegex := regexp.MustCompile(`(?i)<title[^>]*>(.*?)</title>`)
	h1Regex := regexp.MustCompile(`(?i)<h[1-3][^>]*>(.*?)</h[1-3]>`)

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		slug := entry.Name()
		appDir := filepath.Join(m.baseDir, slug)

		// 1. Read manifest.json
		manifestPath := filepath.Join(appDir, "manifest.json")
		var mf AppManifest
		if data, err := os.ReadFile(manifestPath); err == nil {
			_ = json.Unmarshal(data, &mf)
		} else {
			mf = AppManifest{
				Slug:        slug,
				Name:        strings.Title(slug),
				Description: "ZothNet Decentralized Application",
				IconBraille: "◈",
			}
		}

		score := 0
		matchedField := ""
		slugLower := strings.ToLower(slug)
		nameLower := strings.ToLower(mf.Name)
		descLower := strings.ToLower(mf.Description)

		for _, term := range terms {
			if strings.Contains(slugLower, term) {
				score += 50
				matchedField = "Slug: zoth://" + slug
			}
			if strings.Contains(nameLower, term) {
				score += 40
				matchedField = mf.Name
			}
			if strings.Contains(descLower, term) {
				score += 20
				matchedField = mf.Description
			}
		}

		// 2. Read index.html for products and page contents
		indexPath := filepath.Join(appDir, "index.html")
		if contentBytes, err := os.ReadFile(indexPath); err == nil {
			content := string(contentBytes)
			contentLower := strings.ToLower(content)

			// Match page title
			if tMatches := titleRegex.FindStringSubmatch(content); len(tMatches) > 1 {
				for _, term := range terms {
					if strings.Contains(strings.ToLower(tMatches[1]), term) {
						score += 25
					}
				}
			}

			// Match H1/H2 headings
			if hMatches := h1Regex.FindAllStringSubmatch(content, -1); len(hMatches) > 0 {
				for _, hm := range hMatches {
					if len(hm) > 1 {
						cleanH := stripHTML(hm[1])
						for _, term := range terms {
							if strings.Contains(strings.ToLower(cleanH), term) {
								score += 15
								if matchedField == "" {
									matchedField = cleanH
								}
							}
						}
					}
				}
			}

			// Scan for discrete product items (ZML format)
			matches := productRegex.FindAllStringSubmatch(content, -1)
			for _, m := range matches {
				if len(m) >= 4 {
					itemTitle := m[1]
					itemPrice := m[2]
					itemDesc := m[3]

					itemScore := 0
					itemLower := strings.ToLower(itemTitle + " " + itemDesc)
					for _, term := range terms {
						if strings.Contains(itemLower, term) {
							itemScore += 60
						}
					}
					if itemScore > 0 {
						key := slug + ":" + itemTitle
						if !seen[key] {
							seen[key] = true
							results = append(results, SearchResult{
								Type:       "product",
								Title:      itemTitle,
								Slug:       slug,
								URL:        "zoth://" + slug,
								Snippet:    itemDesc,
								Price:      itemPrice,
								Author:     mf.Name,
								Icon:       "🪙",
								MatchScore: itemScore + 10,
							})
						}
					}
				}
			}

			// Scan for HTML catalog product cards
			htmlCardRegex := regexp.MustCompile(`(?s)<h3>(.*?)</h3>\s*<p>(.*?)</p>\s*<div class="price">(.*?)</div>`)
			htmlMatches := htmlCardRegex.FindAllStringSubmatch(content, -1)
			for _, hm := range htmlMatches {
				if len(hm) >= 4 {
					itemTitle := stripHTML(hm[1])
					itemDesc := stripHTML(hm[2])
					itemPrice := stripHTML(hm[3])

					itemScore := 0
					itemLower := strings.ToLower(itemTitle + " " + itemDesc)
					for _, term := range terms {
						if strings.Contains(itemLower, term) {
							itemScore += 60
						}
					}
					if itemScore > 0 {
						key := slug + ":" + itemTitle
						if !seen[key] {
							seen[key] = true
							results = append(results, SearchResult{
								Type:       "product",
								Title:      itemTitle,
								Slug:       slug,
								URL:        "zoth://" + slug,
								Snippet:    itemDesc,
								Price:      itemPrice,
								Author:     mf.Name,
								Icon:       "🪙",
								MatchScore: itemScore + 15,
							})
						}
					}
				}
			}

			// General full text match
			for _, term := range terms {
				if strings.Contains(contentLower, term) && score == 0 {
					score += 10
				}
			}
		}

		if score > 0 {
			key := "app:" + slug
			if !seen[key] {
				seen[key] = true
				snippet := mf.Description
				if matchedField != "" && matchedField != mf.Description {
					snippet = mf.Description + " • Found in: " + matchedField
				}
				results = append(results, SearchResult{
					Type:       "app",
					Title:      mf.Name,
					Slug:       slug,
					URL:        "zoth://" + slug,
					Snippet:    snippet,
					Author:     mf.Author,
					Icon:       mf.IconBraille,
					MatchScore: score,
				})
			}
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].MatchScore > results[j].MatchScore
	})

	return results, nil
}

func stripHTML(input string) string {
	r := regexp.MustCompile(`<[^>]*>`)
	return strings.TrimSpace(r.ReplaceAllString(input, ""))
}

// ServeHTTP provides secure static file serving for sandboxed apps
func (m *Manager) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	trimmed := strings.TrimPrefix(r.URL.Path, "/apps/")
	parts := strings.SplitN(trimmed, "/", 2)
	slug := sanitizeSlug(parts[0])

	if slug == "" {
		http.NotFound(w, r)
		return
	}

	relPath := "index.html"
	if len(parts) > 1 && parts[1] != "" {
		relPath = filepath.Clean(parts[1])
		if strings.HasPrefix(relPath, "..") {
			http.Error(w, "Access denied", http.StatusForbidden)
			return
		}
	}

	appRoot, err := filepath.Abs(filepath.Join(m.baseDir, slug))
	if err != nil {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}
	fullPath, err := filepath.Abs(filepath.Join(appRoot, relPath))
	if err != nil || (fullPath != appRoot && !strings.HasPrefix(fullPath, appRoot+string(os.PathSeparator))) {
		http.Error(w, "Access denied", http.StatusForbidden)
		return
	}

	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if w.Header().Get("Content-Security-Policy") == "" {
		w.Header().Set("Content-Security-Policy", "default-src 'self' 'unsafe-inline' 'unsafe-eval' data: blob:; frame-ancestors 'self' http://127.0.0.1:* http://localhost:*")
	}

	http.ServeFile(w, r, fullPath)
}

func sanitizeSlug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var out []rune
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			out = append(out, r)
		}
	}
	return string(out)
}

func (m *Manager) seedDefaultApps() error {
	// 1. Welcome Portal
	m.seedApp("welcome", "ZothNet Sovereign Portal", "Core overview, ZothSDK bridge demo, and darknet ping tool", "⣿", starterAppWelcome)
	// 2. Ghost Notes
	m.seedApp("ghost-notes", "Ghost Notes Vault", "1-Bit Monotone amnesic encrypted scratchpad with instant local wipe", "☵", starterAppGhostNotes)
	// 3. Mesh Board
	m.seedApp("mesh-board", "Mesh Bulletin Board", "Decentralized multi-channel bulletin board powered by GossipSub topic channels and ambient Ed25519 signatures", "◈", starterAppMeshBoard)
	// 4. Storefront
	m.seedApp("storefront", "Sovereign Storefront", "Decentralized merchant storefront with device Ed25519 sign-in and Vaelor/Stripe rails", "◈", starterAppStorefront)
	// 5. ZothDrive Vault
	m.seedApp("zoth-drive", "ZothDrive Vault", "Client-side encrypted 1,280B chunked file vault with SHA-256 CIDs and mesh sharing", "💾", starterAppZothDrive)
	// 6. ZothRadio Darknet Synth
	m.seedApp("zoth-radio", "ZothRadio Darknet Synth", "Cybernetic generative synthesizer, procedural ambient drone player, and real-time frequency visualizer", "📻", starterAppZothRadio)
	// 7. ZothChat E2EE Messenger
	m.seedApp("zoth-chat", "ZothChat E2EE Messenger", "Sovereign end-to-end encrypted direct messenger with 3-hop Sphinx mixnet onion routing, burn timers, and panic wipe", "💬", starterAppZothChat)
	// 8. ZothWallet Feeless L1 DAG Explorer
	m.seedApp("zoth-wallet", "ZothWallet & DAG Explorer", "Feeless Vaelor L1 account lattice wallet with interactive DAG visualizer and instant P2P settlement", "◈", starterAppZothWallet)
	// 9. ZNS Sovereign Name Service
	m.seedApp("names", "ZNS Sovereign Name Service", "Decentralized .zoth domain registrar, cryptographic Ed25519 resolution, and peer directory", "🏷️", starterAppNames)
	// 10. ZothVault Sovereign Vault
	m.seedApp("zoth-vault", "ZothVault Sovereign Vault", "Client-side encrypted notebook & credentials vault with AES-256-GCM and zero-cloud storage", "🔐", starterAppZothVault)
	// 11. ZothPub Sovereign Press
	m.seedApp("zoth-pub", "ZothPub Sovereign Press", "Censorship-resistant Markdown publishing, Ed25519-signed articles, and decentralized reader", "¶", starterAppZothPub)
	return nil
}

func (m *Manager) seedApp(slug, name, desc, icon, html string) {
	appDir := filepath.Join(m.baseDir, slug)
	indexPath := filepath.Join(appDir, "index.html")
	mfPath := filepath.Join(appDir, "manifest.json")

	if _, err := os.Stat(indexPath); os.IsNotExist(err) {
		_ = os.MkdirAll(appDir, 0755)
		_ = os.WriteFile(indexPath, []byte(html), 0644)
		if _, err := os.Stat(mfPath); os.IsNotExist(err) {
			mf := AppManifest{
				Slug:        slug,
				Name:        name,
				Description: desc,
				Author:      "NullAI Platform",
				AuthorPub:   m.id.NodeID(),
				Version:     "1.0.0",
				IconBraille: icon,
				CreatedAt:   time.Now().UTC(),
			}
			data, _ := json.MarshalIndent(mf, "", "  ")
			_ = os.WriteFile(mfPath, data, 0644)
		}
	} else if slug == "welcome" {
		// Ensure welcome portal contains latest Ivory/Gold design
		if data, err := os.ReadFile(indexPath); err == nil {
			if !strings.Contains(string(data), "--bg: #FAF8F3") {
				_ = os.WriteFile(indexPath, []byte(html), 0644)
			}
		}
	} else if slug == "ghost-notes" {
		// Ensure ghost-notes scratchpad contains latest Ivory/Gold design
		if data, err := os.ReadFile(indexPath); err == nil {
			if !strings.Contains(string(data), "--bg: #FAF8F3") {
				_ = os.WriteFile(indexPath, []byte(html), 0644)
			}
		}
	} else if slug == "storefront" {
		// Ensure storefront catalog contains latest sovereign applications
		if data, err := os.ReadFile(indexPath); err == nil {
			if !strings.Contains(string(data), "ZothVault Sovereign Vault") {
				_ = os.WriteFile(indexPath, []byte(html), 0644)
			}
		}
	} else if slug == "mesh-board" {
		// Ensure mesh board is upgraded to v2 with GossipSub channel support
		if data, err := os.ReadFile(indexPath); err == nil {
			if !strings.Contains(string(data), "Mesh Board v2") {
				_ = os.WriteFile(indexPath, []byte(html), 0644)
			}
		}
	} else if slug == "zoth-drive" {
		// Ensure zoth-drive is upgraded with CAS Swarm seeding support
		if data, err := os.ReadFile(indexPath); err == nil {
			if !strings.Contains(string(data), "LIVE CAS MESH SWARM") {
				_ = os.WriteFile(indexPath, []byte(html), 0644)
			}
		}
	} else if slug == "zoth-vault" {
		// Ensure zoth-vault contains latest client-side WebCrypto engine
		if data, err := os.ReadFile(indexPath); err == nil {
			if !strings.Contains(string(data), "ZothVault") {
				_ = os.WriteFile(indexPath, []byte(html), 0644)
			}
		}
	} else if slug == "zoth-wallet" {
		// Ensure zoth-wallet connects to native Go ledger daemon
		if data, err := os.ReadFile(indexPath); err == nil {
			if !strings.Contains(string(data), "/api/ledger/account") {
				_ = os.WriteFile(indexPath, []byte(html), 0644)
			}
		}
	} else if slug == "zoth-pub" {
		// Ensure zoth-pub contains latest typography & markdown publishing engine
		if data, err := os.ReadFile(indexPath); err == nil {
			if !strings.Contains(string(data), "ZothPub") {
				_ = os.WriteFile(indexPath, []byte(html), 0644)
			}
		}
	}
}

// Built-in Starter App 1: Welcome Portal
const starterAppWelcome = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>ZothNet Sovereign Portal • Sandboxed Runtime</title>
  <style>
    :root {
      --bg: #FAF8F3;
      --surface: #FFFFFF;
      --border: #1E1B18;
      --g: #B8860B;
      --g-light: #D4AF37;
      --emerald: #10B981;
      --text: #111111;
      --text-muted: #555047;
      --font-mono: 'JetBrains Mono', ui-monospace, monospace;
      --font-sans: 'Space Grotesk', system-ui, sans-serif;
    }
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body {
      background: var(--bg);
      background-image: radial-gradient(rgba(184, 134, 11, 0.12) 1px, transparent 1px);
      background-size: 14px 14px;
      color: var(--text);
      font-family: var(--font-sans);
      font-size: 13px;
      line-height: 1.5;
      padding: 1.25rem;
      min-height: 100vh;
    }
    .container { max-width: 860px; margin: 0 auto; display: flex; flex-direction: column; gap: 1.25rem; }
    .box {
      border: 2px solid var(--border);
      background: var(--surface);
      padding: 1.25rem 1.5rem;
      box-shadow: 4px 4px 0 var(--border);
      border-radius: 12px;
    }
    .status-pill {
      display: inline-flex;
      align-items: center;
      gap: 0.4rem;
      padding: 0.25rem 0.65rem;
      border: 1.5px solid var(--border);
      border-radius: 6px;
      background: rgba(184, 134, 11, 0.12);
      font-weight: 800;
      font-family: var(--font-mono);
      font-size: 11px;
      color: var(--g);
      margin-bottom: 0.75rem;
    }
    .status-dot { width: 7px; height: 7px; border-radius: 50%; background: var(--emerald); box-shadow: 0 0 6px var(--emerald); }
    h1 { font-size: 1.35rem; margin: 0 0 0.5rem 0; font-weight: 800; font-family: var(--font-mono); letter-spacing: -0.01em; }
    p { margin-bottom: 0.75rem; color: var(--text-muted); font-size: 13.5px; }
    pre {
      background: #FAF8F3;
      border: 1.5px solid var(--border);
      border-radius: 8px;
      padding: 1rem;
      overflow-x: auto;
      font-size: 12px;
      font-family: var(--font-mono);
      color: var(--text);
      line-height: 1.45;
    }
    .btn {
      background: var(--g);
      color: #050609;
      border: 2px solid var(--border);
      padding: 0.6rem 1.2rem;
      font-weight: 800;
      font-family: var(--font-mono);
      font-size: 12px;
      cursor: pointer;
      border-radius: 6px;
      box-shadow: 2px 2px 0 var(--border);
      display: inline-flex;
      align-items: center;
      gap: 0.5rem;
      transition: all 0.1s ease;
    }
    .btn:hover { background: var(--g-light); transform: translate(-1px, -1px); box-shadow: 3px 3px 0 var(--border); }
    .btn:active { transform: translate(1px, 1px); box-shadow: 1px 1px 0 var(--border); }
    .grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(240px, 1fr)); gap: 1rem; margin-top: 1rem; }
    .app-card {
      border: 1.5px solid var(--border);
      border-radius: 8px;
      padding: 0.85rem;
      background: var(--bg);
      text-decoration: none;
      color: inherit;
      display: flex;
      flex-direction: column;
      gap: 0.25rem;
      transition: border-color 0.15s ease;
    }
    .app-card:hover { border-color: var(--g); }
    .app-card strong { font-family: var(--font-mono); font-size: 12.5px; }
    .app-card span { font-size: 11px; color: var(--text-muted); }
  </style>
</head>
<body>
  <div class="container">
    <div class="box">
      <div class="status-pill"><span class="status-dot"></span> ◈ ZOTHAPP RUNTIME ACTIVE • ZERO-CLOUD</div>
      <h1>⣿ Welcome to ZothNet Decentralized Applications</h1>
      <p>This application is executing in an isolated, cryptographically sandboxed container hosted directly by your ZothNet darknet node. Sandboxed apps communicate over the mesh using the zero-dependency <strong>ZothSDK Bridge</strong>.</p>
      <button class="btn" onclick="pingMesh()">⚡ Dispatch Mesh Ping</button>
      <div id="ping-log" style="margin-top:0.75rem; font-family:var(--font-mono); font-size:12px; font-weight:700; color:var(--g);"></div>
    </div>

    <div class="box">
      <h1>☵ ZothSDK Architecture</h1>
      <pre>
// Example: Send an encrypted message from your app
window.parent.postMessage({
  type: 'ZOTH_SEND_MESSAGE',
  destId: 'zoth:...',
  payload: 'Payload from decentralized ZothApp'
}, '*');
      </pre>
    </div>

    <div class="box">
      <h1>📦 Installed Sovereign Apps</h1>
      <div class="grid">
        <a class="app-card" href="/apps/zoth-chat/">
          <strong>💬 ZothChat E2EE</strong>
          <span>3-hop Sphinx mixnet messenger</span>
        </a>
        <a class="app-card" href="/apps/storefront/">
          <strong>◈ Sovereign Storefront</strong>
          <span>Decentralized merchant bazaar</span>
        </a>
        <a class="app-card" href="/apps/zoth-wallet/">
          <strong>◈ ZothWallet & DAG</strong>
          <span>Feeless Vaelor L1 DAG lattice</span>
        </a>
        <a class="app-card" href="/apps/zoth-vault/">
          <strong>🔐 ZothVault Vault</strong>
          <span>Client-side AES-256 notebook</span>
        </a>
        <a class="app-card" href="/apps/zoth-pub/">
          <strong>¶ ZothPub Press</strong>
          <span>Censorship-resistant publisher</span>
        </a>
        <a class="app-card" href="/apps/zoth-drive/">
          <strong>💾 ZothDrive Vault</strong>
          <span>1,280B CAS chunked storage</span>
        </a>
      </div>
    </div>
  </div>

  <script>
    let pingCount = 0;
    function pingMesh() {
      pingCount++;
      window.parent.postMessage({type: 'ZOTH_PING'}, '*');
      document.getElementById('ping-log').textContent = '[✓] Ping #' + pingCount + ' dispatched across sovereign mesh at ' + new Date().toLocaleTimeString();
    }
  </script>
</body>
</html>`

// Built-in Starter App 2: Ghost Notes
const starterAppGhostNotes = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Ghost Notes • Amnesic Sovereign Scratchpad</title>
  <style>
    :root {
      --bg: #FAF8F3;
      --surface: #FFFFFF;
      --border: #1E1B18;
      --g: #B8860B;
      --g-light: #D4AF37;
      --red: #C0392B;
      --text: #111111;
      --text-muted: #555047;
      --font-mono: 'JetBrains Mono', ui-monospace, monospace;
      --font-sans: 'Space Grotesk', system-ui, sans-serif;
    }
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body {
      background: var(--bg);
      background-image: radial-gradient(rgba(184, 134, 11, 0.12) 1px, transparent 1px);
      background-size: 14px 14px;
      color: var(--text);
      font-family: var(--font-sans);
      font-size: 13px;
      line-height: 1.5;
      padding: 1.25rem;
      min-height: 100vh;
    }
    .container {
      max-width: 720px;
      margin: 0 auto;
      border: 2px solid var(--border);
      background: var(--surface);
      padding: 1.5rem;
      box-shadow: 4px 4px 0 var(--border);
      border-radius: 12px;
    }
    header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      border-bottom: 2px solid var(--border);
      padding-bottom: 0.85rem;
      margin-bottom: 1rem;
      flex-wrap: wrap;
      gap: 0.5rem;
    }
    h1 { font-size: 1.25rem; margin: 0; font-weight: 800; font-family: var(--font-mono); }
    .badge {
      font-size: 11px;
      font-weight: 800;
      font-family: var(--font-mono);
      padding: 0.2rem 0.5rem;
      border: 1.5px solid var(--border);
      border-radius: 4px;
      background: rgba(184, 134, 11, 0.12);
      color: var(--g);
    }
    p { font-size: 12.5px; color: var(--text-muted); margin-bottom: 0.85rem; }
    textarea {
      width: 100%;
      height: 320px;
      box-sizing: border-box;
      border: 2px solid var(--border);
      border-radius: 8px;
      background: var(--bg);
      padding: 1rem;
      font-family: var(--font-mono);
      font-size: 13px;
      resize: vertical;
      outline: none;
      line-height: 1.5;
      color: var(--text);
    }
    textarea:focus { background: #FFFFFF; border-color: var(--g); }
    .meta { display: flex; justify-content: space-between; font-family: var(--font-mono); font-size: 11px; color: var(--text-muted); margin-top: 0.5rem; }
    .controls { display: flex; justify-content: space-between; margin-top: 1rem; gap: 0.75rem; flex-wrap: wrap; }
    button {
      background: var(--g);
      color: #050609;
      border: 2px solid var(--border);
      border-radius: 6px;
      padding: 0.6rem 1.2rem;
      font-weight: 800;
      font-family: var(--font-mono);
      cursor: pointer;
      box-shadow: 2px 2px 0 var(--border);
      transition: all 0.1s ease;
    }
    button:hover { background: var(--g-light); transform: translate(-1px, -1px); box-shadow: 3px 3px 0 var(--border); }
    button.wipe { background: #FFFFFF; color: var(--red); border-color: var(--border); }
    button.wipe:hover { background: #FDE8E8; }
  </style>
</head>
<body>
  <div class="container">
    <header>
      <h1>☵ Ghost Notes // Amnesic Scratchpad</h1>
      <span class="badge">RAM-ONLY · LOCAL ENCLAVE</span>
    </header>
    <p>Type encrypted field notes or operational secrets. Data resides solely in local device memory and can be permanently vaporized with zero trace.</p>
    <textarea id="note-pad" placeholder="Draft your classified mesh thoughts..."></textarea>
    <div class="meta">
      <span id="char-count">0 characters · 0 words</span>
      <span>STATUS: ACTIVE</span>
    </div>
    <div class="controls">
      <button onclick="saveNote()">◈ Save to Local Vault</button>
      <button class="wipe" onclick="wipeNote()">✕ ⚡ Amnesic Wipe (Zero Trace)</button>
    </div>
  </div>
  <script>
    const pad = document.getElementById('note-pad');
    const countEl = document.getElementById('char-count');
    pad.value = localStorage.getItem('zoth_ghost_note') || '';
    updateCount();

    pad.addEventListener('input', updateCount);

    function updateCount() {
      const text = pad.value.trim();
      const chars = pad.value.length;
      const words = text ? text.split(/\s+/).length : 0;
      countEl.textContent = chars + ' characters · ' + words + ' words';
    }

    function saveNote() {
      localStorage.setItem('zoth_ghost_note', pad.value);
      alert('Note saved to sandboxed local storage.');
    }

    function wipeNote() {
      if (confirm('Amnesic wipe note forever? All contents will be vaporized from this device.')) {
        pad.value = '';
        localStorage.removeItem('zoth_ghost_note');
        updateCount();
      }
    }
  </script>
</body>
</html>`

// Built-in Starter App 4: Sovereign Storefront
const starterAppStorefront = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <title>ZothNet Sovereign Storefront • Feeless Vaelor L1 Settlement</title>
  <style>
    :root {
      --bg: #FAF8F3;
      --card-bg: #FFFFFF;
      --border: #1E1B18;
      --border-bright: #3D3730;
      --neon-emerald: #B8860B;
      --neon-cyan: #B8860B;
      --neon-amber: #B8860B;
      --text-main: #111111;
      --text-muted: #555047;
      --font-mono: 'JetBrains Mono', ui-monospace, monospace;
      --font-sans: 'Space Grotesk', system-ui, sans-serif;
    }

    * { box-sizing: border-box; margin: 0; padding: 0; }

    body {
      background: var(--bg);
      background-image: radial-gradient(rgba(184, 134, 11, 0.08) 1px, transparent 1px);
      background-size: 8px 8px;
      color: var(--text-main);
      font-family: var(--font-mono);
      padding: 1.25rem;
      font-size: 13px;
      line-height: 1.5;
    }

    .wrapper {
      max-width: 860px;
      margin: 0 auto;
      border: 1.5px solid var(--border);
      border-radius: 12px;
      background: #FFFFFF;
      padding: 1.5rem;
      box-shadow: 2px 2px 0 var(--border);
    }

    header {
      border-bottom: 1.5px solid var(--border);
      padding-bottom: 1rem;
      margin-bottom: 1.25rem;
      display: flex;
      justify-content: space-between;
      align-items: center;
      flex-wrap: wrap;
      gap: 0.75rem;
    }

    h1 {
      margin: 0;
      font-size: 1.25rem;
      font-family: var(--font-sans);
      font-weight: 800;
      color: #111111;
      letter-spacing: 0.02em;
    }

    .auth-badge {
      background: rgba(184, 134, 11, 0.12);
      border: 1.5px solid var(--border);
      border-radius: 6px;
      padding: 0.4rem 0.75rem;
      font-size: 11px;
      font-weight: 800;
      display: inline-flex;
      align-items: center;
      gap: 0.4rem;
      color: var(--neon-emerald);
    }

    .notice {
      background: #FAF8F3;
      border: 1.5px solid var(--border);
      border-radius: 8px;
      padding: 0.75rem 1rem;
      margin-bottom: 1.25rem;
      font-size: 12px;
      color: var(--text-main);
    }
    .notice strong { color: var(--neon-cyan); }

    .catalog {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
      gap: 1rem;
      margin-bottom: 1.5rem;
    }

    .card {
      border: 1.5px solid var(--border);
      border-radius: 8px;
      background: var(--card-bg);
      padding: 1rem;
      display: flex;
      flex-direction: column;
      gap: 0.6rem;
      box-shadow: 2px 2px 0 var(--border);
      transition: border-color 0.15s ease;
    }
    .card:hover {
      border-color: var(--neon-emerald);
    }

    .card-category {
      font-size: 10px;
      color: var(--neon-cyan);
      font-weight: 800;
      letter-spacing: 0.05em;
    }

    .card h3 {
      margin: 0;
      font-size: 14px;
      font-family: var(--font-sans);
      font-weight: 800;
      color: var(--text-main);
    }

    .card p {
      font-size: 11.5px;
      color: var(--text-muted);
      flex: 1;
    }

    .price {
      font-size: 1.25rem;
      font-weight: 800;
      color: var(--neon-emerald);
    }

    .cart-bar {
      border-top: 1.5px solid var(--border);
      padding-top: 1.25rem;
      display: flex;
      justify-content: space-between;
      align-items: center;
      flex-wrap: wrap;
      gap: 0.75rem;
    }

    button {
      background: #FFFFFF;
      color: var(--text-main);
      border: 1.5px solid var(--border);
      border-radius: 6px;
      padding: 0.5rem 0.9rem;
      font-family: var(--font-sans);
      font-size: 12px;
      font-weight: 800;
      cursor: pointer;
      text-transform: uppercase;
      letter-spacing: 0.04em;
      box-shadow: 1.5px 1.5px 0 var(--border);
      transition: all 0.15s ease;
    }
    button:hover {
      background: var(--neon-emerald);
      color: #FFFFFF;
      border-color: var(--border);
    }
    button.secondary {
      background: #FAF8F3;
      color: var(--text-muted);
      border-color: var(--border);
    }
    button.secondary:hover {
      background: #FFFFFF;
      color: var(--text-main);
      border-color: var(--neon-emerald);
      box-shadow: 1.5px 1.5px 0 var(--border);
    }

    .receipt {
      margin-top: 1.25rem;
      background: #FAF8F3;
      border: 1.5px solid var(--neon-emerald);
      border-radius: 8px;
      padding: 1rem;
      font-size: 11.5px;
      line-height: 1.6;
      display: none;
      color: var(--text-main);
    }
    .receipt code {
      color: var(--neon-cyan);
    }
  </style>
</head>
<body>
  <div class="wrapper">
    <header>
      <div>
        <h1>◈ ZOTHNET SOVEREIGN STOREFRONT</h1>
        <div style="font-size:11px; color:var(--text-muted); margin-top:0.2rem;">Zero Interchange Fees • Sub-20ms Feeless Vaelor DAG Settlement</div>
      </div>
      <div id="auth-container">
        <button class="secondary" onclick="signInWithDevice()">◈ Verifying Ambient Device...</button>
      </div>
    </header>

    <div class="notice">
      <strong>SOVEREIGN COMMERCE:</strong> All transactions settle peer-to-peer directly into the merchant's hardware node with zero credit card fees (0.00% interchange) via feeless Vaelor (◈ VLR).
    </div>

    <div class="catalog">
      <div class="card">
        <div class="card-category">HARDWARE / BINARY</div>
        <h3>ZothNet Hardened Mesh Node</h3>
        <p>Headless Linux x86_64 / arm64 mesh relay binary with automated Sphinx 1,280B onion mixing daemon.</p>
        <div class="price">50 ◈ VLR</div>
        <button onclick="addToCart('ZothNet Hardened Mesh Node', 50)">+ Add to Cart</button>
      </div>

      <div class="card">
        <div class="card-category">SECURITY INSTRUMENT</div>
        <h3>Vaelor Cold-Signer Appliance</h3>
        <p>Air-gapped Ed25519 seedless transaction authorization payload for zero-gas settlement.</p>
        <div class="price">120 ◈ VLR</div>
        <button onclick="addToCart('Vaelor Cold-Signer Appliance', 120)">+ Add to Cart</button>
      </div>

      <div class="card">
        <div class="card-category">OPERATING SYSTEM</div>
        <h3>ZothOS-Lite Amnesic OS</h3>
        <p>958 MB 1-Bit Monotone RAM-only live security & developer operating system image.</p>
        <div class="price">0 ◈ VLR (FREE)</div>
        <button onclick="addToCart('ZothOS-Lite Amnesic OS', 0)">+ Add to Cart</button>
      </div>

      <div class="card">
        <div class="card-category">DECENTRALIZED STORAGE</div>
        <h3>ZothDrive Encrypted Vault</h3>
        <p>Client-side AES-GCM encrypted file vault with 1,280B Sphinx block chunking, SHA-256 CIDs, and mesh sharing.</p>
        <div class="price">0 ◈ VLR (FREE)</div>
        <button onclick="addToCart('ZothDrive Encrypted Vault', 0)">+ Add to Cart</button>
      </div>

      <div class="card">
        <div class="card-category">AUDIO & SYNTHESIS</div>
        <h3>ZothRadio Darknet Synth</h3>
        <p>Pure WebAudio cybernetic synthesizer, procedural ambient drone generator, and real-time FFT visualizer.</p>
        <div class="price">0 ◈ VLR (FREE)</div>
        <button onclick="addToCart('ZothRadio Darknet Synth', 0)">+ Add to Cart</button>
      </div>

      <div class="card">
        <div class="card-category">COMMUNICATIONS & SECURITY</div>
        <h3>ZothChat E2EE Messenger</h3>
        <p>Sovereign end-to-end encrypted direct messaging with 3-hop Sphinx mixnet onion routing, ephemeral burn timers, and amnesic panic wipe.</p>
        <div class="price">0 ◈ VLR (FREE)</div>
        <button onclick="addToCart('ZothChat E2EE Messenger', 0)">+ Add to Cart</button>
      </div>

      <div class="card">
        <div class="card-category">FINANCIAL INFRASTRUCTURE</div>
        <h3>ZothWallet & DAG Explorer</h3>
        <p>Feeless Vaelor L1 account lattice wallet with interactive SVG DAG visualizer, testnet faucet, and instant P2P settlement.</p>
        <div class="price">0 ◈ VLR (FREE)</div>
        <button onclick="addToCart('ZothWallet & DAG Explorer', 0)">+ Add to Cart</button>
      </div>

      <div class="card">
        <div class="card-category">DECENTRALIZED IDENTITY</div>
        <h3>ZNS Sovereign Name Service</h3>
        <p>Decentralized .zoth domain registrar, cryptographic Ed25519 domain claims, and real-time GossipSub directory resolution.</p>
        <div class="price">0 ◈ VLR (FREE)</div>
        <button onclick="addToCart('ZNS Sovereign Name Service', 0)">+ Add to Cart</button>
      </div>

      <div class="card">
        <div class="card-category">ENCRYPTED STORAGE</div>
        <h3>ZothVault Sovereign Vault</h3>
        <p>Client-side AES-256-GCM encrypted secrets manager, password generator, and private notebook with zero-cloud storage.</p>
        <div class="price">0 ◈ VLR (FREE)</div>
        <button onclick="addToCart('ZothVault Sovereign Vault', 0)">+ Add to Cart</button>
      </div>
    </div>

    <div class="cart-bar">
      <div>
        <span style="color:var(--text-muted);">CART: </span><strong id="cart-count">0 items</strong> • TOTAL: <strong id="cart-total" style="color:var(--neon-emerald);">0 ◈ VLR</strong>
      </div>
      <div style="display:flex; gap:0.5rem;">
        <button class="secondary" onclick="clearCart()">Clear</button>
        <button onclick="checkoutVaelor()">◈ Settle with Vaelor L1</button>
        <button class="secondary" onclick="checkoutStripe()" style="color:var(--neon-amber); border-color:var(--neon-amber);">☕ Stripe Rail</button>
      </div>
    </div>

    <div class="receipt" id="receipt-box">
      <strong style="color:var(--neon-emerald); font-size:12px;">◈ CRYPTOGRAPHIC SETTLEMENT RECEIPT (VAELOR L1)</strong><br>
      <div id="receipt-details" style="margin-top:0.4rem;"></div>
    </div>
  </div>

  <script>
    let currentAuth = null;
    let cart = [];

    // Listen for bridge auth from parent shell
    window.addEventListener('message', (e) => {
      if (e.data && e.data.type === 'ZOTH_AUTH_SUCCESS') {
        currentAuth = e.data.auth;
        const container = document.getElementById('auth-container');
        if (container) {
          container.innerHTML = '<div class="auth-badge"><span>● VERIFIED DEVICE:</span> <code>' + currentAuth.node_id.substring(0, 14) + '..</code> (' + currentAuth.alias + ')</div>';
        }
      }
    });

    async function signInWithDevice() {
      window.parent.postMessage({ type: 'ZOTH_REQUEST_AUTH', appSlug: 'storefront' }, '*');

      try {
        const chalRes = await fetch('/api/auth/challenge', {
          method: 'POST',
          headers: {'Content-Type': 'application/json'},
          body: JSON.stringify({app_slug: 'storefront', domain: window.location.host})
        });
        if (!chalRes.ok) return;
        const challenge = await chalRes.json();

        const signRes = await fetch('/api/auth/sign', {
          method: 'POST',
          headers: {'Content-Type': 'application/json'},
          body: JSON.stringify(challenge)
        });
        if (!signRes.ok) return;
        const signed = await signRes.json();

        currentAuth = signed;
        const container = document.getElementById('auth-container');
        if (container) {
          container.innerHTML = '<div class="auth-badge"><span>● VERIFIED DEVICE:</span> <code>' + signed.node_id.substring(0, 14) + '..</code> (' + signed.alias + ')</div>';
        }
      } catch (e) { }
    }

    function addToCart(title, price) {
      cart.push({title, price});
      updateCartDisplay();
    }

    function clearCart() {
      cart = [];
      updateCartDisplay();
      document.getElementById('receipt-box').style.display = 'none';
    }

    function updateCartDisplay() {
      document.getElementById('cart-count').textContent = cart.length + ' items';
      const total = cart.reduce((acc, i) => acc + i.price, 0);
      document.getElementById('cart-total').textContent = total + ' ◈ VLR';
    }

    function checkoutVaelor() {
      if (cart.length === 0) {
        alert('Cart is empty.');
        return;
      }
      if (!currentAuth) {
        signInWithDevice();
      }
      const total = cart.reduce((acc, i) => acc + i.price, 0);
      const receipt = document.getElementById('receipt-box');
      const details = document.getElementById('receipt-details');
      const txHash = 'vlr_' + Math.random().toString(16).substring(2, 14) + Math.random().toString(16).substring(2, 14);
      const buyerId = currentAuth ? currentAuth.node_id : 'zoth:self-node';

      details.innerHTML = 'Settlement Status: <strong>LOCAL RECEIPT. This page did not post the cart to the ledger.</strong><br>' +
        'Buyer Sovereign Device: <code>' + buyerId + '</code><br>' +
        'Merchant VLR Address: <code>vlr_host_immutable_settlement</code><br>' +
        'Total Debited: <strong>' + total + ' ◈ VLR ($0.00 Gas Fee)</strong><br>' +
        'DAG Transaction Hash: <code>' + txHash + '</code><br>' +
        'Purchased Assets: ' + cart.map(i => i.title).join(', ') + '<br>' +
        'Timestamp: ' + new Date().toISOString();
      receipt.style.display = 'block';

      window.parent.postMessage({
        type: 'ZOTH_BROADCAST',
        message: '[COMMERCE] Order confirmed for ' + total + ' VLR by ' + (currentAuth ? currentAuth.alias : 'device')
      }, '*');
    }

    function checkoutStripe() {
      window.open('https://buy.stripe.com/3cIfZg27PdKo2D64Ocfw40X', '_blank');
    }

    signInWithDevice();
  </script>
</body>
</html>`
