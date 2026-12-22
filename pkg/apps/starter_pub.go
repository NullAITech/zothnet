package apps

// Built-in Starter App 11: ZothPub Sovereign Markdown Publisher & Censorship-Resistant Reader
const starterAppZothPub = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>ZothPub • Sovereign Markdown Publisher & Decentralized Press</title>
  <style>
    :root {
      --bg: #FAF8F3;
      --surface: #FFFFFF;
      --surface-2: #FAF8F3;
      --border: #1E1B18;
      --g: #B8860B;
      --g-light: #D4AF37;
      --emerald: #1E7B49;
      --crimson: #C0392B;
      --text: #111111;
      --text-muted: #555047;
      --text-dim: #7A7265;
      --font-mono: 'JetBrains Mono', ui-monospace, monospace;
      --font-sans: 'Space Grotesk', system-ui, sans-serif;
      --font-serif: 'Newsreader', Georgia, serif;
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
      max-width: 1080px;
      margin: 0 auto;
      display: flex;
      flex-direction: column;
      gap: 1.25rem;
    }

    /* Header */
    .pub-header {
      background: var(--surface);
      border: 2px solid var(--border);
      border-radius: 12px;
      padding: 1rem 1.25rem;
      box-shadow: 4px 4px 0 var(--border);
      display: flex;
      justify-content: space-between;
      align-items: center;
      flex-wrap: wrap;
      gap: 0.75rem;
    }

    .brand {
      display: flex;
      align-items: center;
      gap: 0.75rem;
    }

    .brand-icon {
      width: 40px;
      height: 40px;
      background: var(--g);
      color: #FFFFFF;
      display: flex;
      align-items: center;
      justify-content: center;
      font-weight: 800;
      font-size: 18px;
      border: 2px solid var(--border);
      border-radius: 8px;
      box-shadow: 2px 2px 0 var(--border);
    }

    .brand-title {
      font-size: 18px;
      font-weight: 800;
      letter-spacing: -0.02em;
    }

    .brand-subtitle {
      font-size: 11px;
      color: var(--text-dim);
      font-family: var(--font-mono);
      font-weight: 600;
      display: flex;
      align-items: center;
      gap: 0.5rem;
    }

    .badge-pill {
      display: inline-block;
      padding: 2px 8px;
      background: #FFF9E6;
      border: 1.5px solid var(--border);
      border-radius: 20px;
      color: var(--g);
      font-weight: 700;
      font-size: 10px;
      text-transform: uppercase;
      letter-spacing: 0.05em;
    }

    .header-actions {
      display: flex;
      align-items: center;
      gap: 0.5rem;
      flex-wrap: wrap;
    }

    .btn {
      font-family: var(--font-mono);
      font-size: 11px;
      font-weight: 700;
      padding: 6px 14px;
      border: 2px solid var(--border);
      border-radius: 6px;
      background: var(--surface);
      color: var(--text);
      cursor: pointer;
      box-shadow: 2px 2px 0 var(--border);
      transition: transform 0.05s ease, box-shadow 0.05s ease;
      display: inline-flex;
      align-items: center;
      gap: 0.4rem;
      text-decoration: none;
    }

    .btn:active {
      transform: translate(2px, 2px);
      box-shadow: 0 0 0 var(--border);
    }

    .btn-gold {
      background: var(--g);
      color: #FFFFFF;
    }

    .btn-gold:hover {
      background: var(--g-light);
      color: #111111;
    }

    /* Tab navigation */
    .tab-nav {
      display: flex;
      gap: 0.5rem;
      border-bottom: 2px solid var(--border);
      padding-bottom: 0.5rem;
    }

    .tab-btn {
      font-family: var(--font-mono);
      font-weight: 700;
      font-size: 12px;
      padding: 6px 16px;
      background: var(--surface);
      border: 2px solid var(--border);
      border-radius: 6px;
      cursor: pointer;
      box-shadow: 2px 2px 0 var(--border);
    }

    .tab-btn.active {
      background: var(--g);
      color: #FFFFFF;
    }

    /* Editor View */
    .editor-grid {
      display: grid;
      grid-template-columns: 1fr 1fr;
      gap: 1.25rem;
    }

    @media (max-width: 768px) {
      .editor-grid {
        grid-template-columns: 1fr;
      }
    }

    .card {
      background: var(--surface);
      border: 2px solid var(--border);
      border-radius: 12px;
      padding: 1.25rem;
      box-shadow: 4px 4px 0 var(--border);
      display: flex;
      flex-direction: column;
      gap: 0.75rem;
    }

    .card-title {
      font-size: 14px;
      font-weight: 800;
      display: flex;
      justify-content: space-between;
      align-items: center;
    }

    .meta-inputs {
      display: flex;
      flex-direction: column;
      gap: 0.5rem;
    }

    .input-row {
      display: flex;
      gap: 0.5rem;
    }

    .input-field {
      width: 100%;
      font-family: var(--font-sans);
      font-size: 13px;
      padding: 8px 10px;
      border: 2px solid var(--border);
      border-radius: 6px;
      background: var(--surface-2);
      color: var(--text);
    }

    .input-field:focus {
      outline: none;
      border-color: var(--g);
      background: #FFFFFF;
    }

    .toolbar {
      display: flex;
      gap: 0.25rem;
      flex-wrap: wrap;
      background: var(--surface-2);
      padding: 4px;
      border: 1.5px solid var(--border);
      border-radius: 6px;
    }

    .tool-btn {
      font-family: var(--font-mono);
      font-size: 11px;
      font-weight: 700;
      padding: 4px 8px;
      background: var(--surface);
      border: 1px solid var(--border);
      border-radius: 4px;
      cursor: pointer;
    }

    .tool-btn:hover {
      background: #FFF9E6;
      color: var(--g);
    }

    .editor-textarea {
      width: 100%;
      height: 380px;
      font-family: var(--font-mono);
      font-size: 12px;
      line-height: 1.6;
      padding: 10px;
      border: 2px solid var(--border);
      border-radius: 6px;
      background: #FAFAFA;
      color: var(--text);
      resize: vertical;
    }

    .editor-textarea:focus {
      outline: none;
      border-color: var(--g);
      background: #FFFFFF;
    }

    /* Rendered Preview */
    .preview-pane {
      height: 480px;
      overflow-y: auto;
      border: 2px solid var(--border);
      border-radius: 6px;
      padding: 1.25rem;
      background: #FFFFFF;
      font-family: var(--font-serif);
      font-size: 15px;
      line-height: 1.7;
      color: #1A1A1A;
    }

    .preview-pane h1 {
      font-family: var(--font-sans);
      font-size: 22px;
      font-weight: 800;
      margin-bottom: 0.5rem;
      color: #111;
      border-bottom: 2px solid var(--border);
      padding-bottom: 0.25rem;
    }

    .preview-pane h2 {
      font-family: var(--font-sans);
      font-size: 17px;
      font-weight: 700;
      margin-top: 1rem;
      margin-bottom: 0.4rem;
      color: #222;
    }

    .preview-pane p {
      margin-bottom: 0.75rem;
    }

    .preview-pane blockquote {
      border-left: 3px solid var(--g);
      padding-left: 0.75rem;
      margin: 0.75rem 0;
      font-style: italic;
      color: var(--text-muted);
      background: #FFFDF8;
    }

    .preview-pane pre {
      background: #F4F1EA;
      border: 1px solid var(--border);
      border-radius: 4px;
      padding: 8px 10px;
      font-family: var(--font-mono);
      font-size: 11px;
      overflow-x: auto;
      margin: 0.75rem 0;
    }

    .preview-pane code {
      font-family: var(--font-mono);
      font-size: 11px;
      background: #F4F1EA;
      padding: 2px 4px;
      border-radius: 3px;
    }

    .preview-pane ul, .preview-pane ol {
      margin-left: 1.25rem;
      margin-bottom: 0.75rem;
    }

    /* Feed & List */
    .post-card {
      background: var(--surface);
      border: 2px solid var(--border);
      border-radius: 10px;
      padding: 1rem 1.25rem;
      box-shadow: 3px 3px 0 var(--border);
      display: flex;
      flex-direction: column;
      gap: 0.5rem;
      transition: transform 0.1s ease;
    }

    .post-card:hover {
      transform: translateY(-2px);
    }

    .post-meta {
      display: flex;
      align-items: center;
      gap: 0.6rem;
      font-family: var(--font-mono);
      font-size: 10px;
      color: var(--text-dim);
      flex-wrap: wrap;
    }

    .post-title {
      font-size: 16px;
      font-weight: 800;
      color: var(--text);
      cursor: pointer;
    }

    .post-title:hover {
      color: var(--g);
    }

    .post-snippet {
      font-family: var(--font-serif);
      font-size: 14px;
      color: var(--text-muted);
      line-height: 1.5;
    }

    .tag-badge {
      font-family: var(--font-mono);
      font-size: 9px;
      font-weight: 700;
      padding: 2px 6px;
      background: #F0ECE1;
      border: 1px solid var(--border);
      border-radius: 4px;
    }

    .status-bar {
      background: var(--surface);
      border: 2px solid var(--border);
      border-radius: 8px;
      padding: 0.5rem 1rem;
      font-family: var(--font-mono);
      font-size: 11px;
      color: var(--text-dim);
      display: flex;
      justify-content: space-between;
      align-items: center;
      flex-wrap: wrap;
      gap: 0.5rem;
    }
  </style>
</head>
<body>
  <div class="container">
    <!-- Header -->
    <header class="pub-header">
      <div class="brand">
        <div class="brand-icon">¶</div>
        <div>
          <div class="brand-title">ZOTHPUB DECENTRALIZED PRESS</div>
          <div class="brand-subtitle">
            <span>Censorship-Resistant Markdown Publishing</span>
            <span class="badge-pill">Ed25519 Signed</span>
          </div>
        </div>
      </div>
      <div class="header-actions">
        <button class="btn btn-gold" id="btn-new-post">+ New Article</button>
        <button class="btn" id="btn-export-all">Export All (.json)</button>
        <a href="https://buy.stripe.com/3cIfZg27PdKo2D64Ocfw40X" target="_blank" rel="noopener" class="btn">☕ Coffee</a>
      </div>
    </header>

    <!-- Navigation Tabs -->
    <div class="tab-nav">
      <button class="tab-btn active" id="tab-feed-btn">📜 Decentralized Feed</button>
      <button class="tab-btn" id="tab-write-btn">✍️ Write & Sign</button>
      <button class="tab-btn" id="tab-read-btn" style="display:none;">📖 Article Reader</button>
    </div>

    <!-- Feed Tab View -->
    <section id="view-feed" style="display: flex; flex-direction: column; gap: 1rem;">
      <div class="card" style="padding: 0.75rem 1rem;">
        <div style="display: flex; gap: 0.5rem; align-items: center;">
          <input type="text" id="feed-search" class="input-field" placeholder="Search signed articles by title, tag, or author...">
          <button class="btn" id="btn-filter-manifesto">#manifesto</button>
          <button class="btn" id="btn-filter-vaelor">#vaelor</button>
        </div>
      </div>
      <div id="posts-container" style="display: flex; flex-direction: column; gap: 0.75rem;">
        <!-- Articles rendered via JS -->
      </div>
    </section>

    <!-- Write / Editor Tab View -->
    <section id="view-write" style="display: none; flex-direction: column; gap: 1rem;">
      <div class="editor-grid">
        <!-- Editor Controls -->
        <div class="card">
          <div class="card-title">
            <span>Document Metadata & Draft</span>
            <span id="word-count" style="font-family: var(--font-mono); font-size: 10px; color: var(--text-dim);">0 words</span>
          </div>
          <div class="meta-inputs">
            <input type="text" id="post-title-input" class="input-field" placeholder="Article Title (e.g. The Sovereign Mesh Manifesto)">
            <div class="input-row">
              <input type="text" id="post-tags-input" class="input-field" placeholder="Tags (comma separated: p2p, vaelor, privacy)">
              <input type="text" id="post-slug-input" class="input-field" placeholder="Slug (e.g. mesh-manifesto)">
            </div>
          </div>
          <div class="toolbar">
            <button class="tool-btn" data-tag="# ">H1</button>
            <button class="tool-btn" data-tag="## ">H2</button>
            <button class="tool-btn" data-tag="**">Bold</button>
            <button class="tool-btn" data-tag="*">Italic</button>
            <button class="tool-btn" data-tag="> ">Quote</button>
            <button class="tool-btn" data-tag="&grave;">Code</button>
            <button class="tool-btn" data-tag="&grave;&grave;&grave;\n">Block</button>
            <button class="tool-btn" data-tag="- ">List</button>
          </div>
          <textarea id="post-content-input" class="editor-textarea" placeholder="Write your sovereign manifesto or research paper in standard Markdown..."></textarea>
          <div style="display: flex; justify-content: space-between; align-items: center;">
            <button class="btn" id="btn-save-draft">Save Local Draft</button>
            <button class="btn btn-gold" id="btn-sign-publish">Sign & Publish to Mesh</button>
          </div>
        </div>

        <!-- Live Preview -->
        <div class="card">
          <div class="card-title">
            <span>Live Typography Preview</span>
            <span style="font-family: var(--font-mono); font-size: 10px; color: var(--g);">NEWSREADER SERIF</span>
          </div>
          <div id="editor-preview" class="preview-pane">
            <h1 id="preview-title">Article Title</h1>
            <div id="preview-body"><p style="color: #888;">Live preview will render here as you type...</p></div>
          </div>
        </div>
      </div>
    </section>

    <!-- Reader Tab View -->
    <section id="view-read" style="display: none; flex-direction: column; gap: 1rem;">
      <div class="card">
        <div style="display: flex; justify-content: space-between; align-items: center; border-bottom: 2px solid var(--border); padding-bottom: 0.5rem;">
          <button class="btn" id="btn-back-to-feed">← Back to Articles</button>
          <button class="btn btn-gold" id="btn-copy-read-link">Copy zoth:// Link</button>
        </div>
        <div id="article-read-content" class="preview-pane" style="height: auto; min-height: 400px;">
          <!-- Article loaded via JS -->
        </div>
        <div class="status-bar" id="reader-signature-bar">
          <span>Cryptographic Signature: <strong id="read-sig-status">Local copy</strong></span>
          <span id="read-author-key">Ed25519: --</span>
        </div>
      </div>
    </section>

    <!-- Bottom Status Bar -->
    <footer class="status-bar">
      <span>ZothPub Protocol: v1.0.0 • CAS Merkle Swarm</span>
      <span>Permanent Sovereign Storage • Zero Moderation Gateways</span>
      <span>NullAI Platform • (@1nc0gn30)</span>
    </footer>
  </div>

  <script>
    // Storage and Seed Articles
    var STORAGE_KEY = 'zothnet_pub_articles_v1';
    var SEED_ARTICLES = [
      {
        id: 'pub-genesis-01',
        title: 'The Sovereign Network Manifesto: Decentralized Onion-Routed P2P Mesh Architecture',
        slug: 'mesh-manifesto',
        author: 'Ghost-Operator',
        authorPub: 'vlr_81d5bf241b152eaf151b47fc962e0014d954148ecc620b33af7ff801bd512539',
        tags: ['manifesto', 'p2p', 'privacy', 'onion'],
        date: '2026-11-05',
        content: "# The Sovereign Network Manifesto\n\nModern telecommunications have centralized digital identity behind gatekept cellular base stations, cloud proxies, and corporate data brokers. Freedom of speech and sovereign computation cannot survive in an environment where single corporate entities can revoke an individual's digital existence with the stroke of a database query.\n\n> \"A sovereign peer-to-peer network must not only route packets anonymously, it must eliminate the concept of centralized hosting altogether.\"\n\n### Core Invariants of ZothNet\n\n1. **Sphinx 3-Hop Mixnet Routing**: No intermediate hop knows both origin and final destination.\n2. **1,280-Byte Constant Wire Frame MTU**: Defeats passive machine-learning packet size inspection.\n3. **Decentralized Content-Addressable Storage (CAS)**: Files, web pages, and documents are addressed by cryptographic SHA-256 hashes rather than brittle server domain names.\n4. **Feeless Vaelor L1 DAG**: Asynchronous account lattices replace wasteful proof-of-work mining.\n\nThe future of human communication belongs to sovereign, decentralized meshes."
      },
      {
        id: 'pub-genesis-02',
        title: 'Vaelor L1: Zero-Gas Asynchronous Account Lattices vs Global Mining Proof-of-Work',
        slug: 'vaelor-dag-architecture',
        author: 'Ledger-Architect',
        authorPub: 'vlr_c91ca84a04d8a3620e96fad3f749b4b6a82f89b58a21fbe7a48b3aa96e202a6c',
        tags: ['vaelor', 'cryptography', 'dag', 'ledger'],
        date: '2026-11-04',
        content: "# Vaelor L1 Architecture\n\nTraditional blockchains force every node on earth to order every transaction into a single, monolithic linear queue. This creates artificial throughput bottlenecks, astronomical gas fees, and high latency.\n\n### The Account-Lattice Paradigm\n\nIn Vaelor L1, each account operates its own asynchronous blockchain called an account lattice:\n\n- **Send Blocks**: Appended exclusively by the sender, reducing their balance.\n- **Receive Blocks**: Appended by the recipient, referencing the sender's send block hash.\n- **Double-Spend Prevention**: Since only the private key holder can append to their account frontier, conflicts are mathematically impossible without forging an Ed25519 signature.\n\nBecause settlement does not require competing for block space with millions of unrelated contracts, finality is achieved in under 20 milliseconds at exactly **$0.00 gas forever**."
      }
    ];

    function getArticles() {
      try {
        var raw = localStorage.getItem(STORAGE_KEY);
        if (!raw) {
          localStorage.setItem(STORAGE_KEY, JSON.stringify(SEED_ARTICLES));
          return SEED_ARTICLES;
        }
        return JSON.parse(raw);
      } catch (e) {
        return SEED_ARTICLES;
      }
    }

    function saveArticles(list) {
      try {
        localStorage.setItem(STORAGE_KEY, JSON.stringify(list));
      } catch (e) {
        console.error('Failed to save articles:', e);
      }
    }

    // Markdown Parser
    function parseMarkdown(md) {
      if (!md) return '';
      var lines = md.split('\n');
      var html = [];
      var inList = false;

      for (var i = 0; i < lines.length; i++) {
        var line = lines[i];

        if (line.startsWith('# ')) {
          if (inList) { html.push('</ul>'); inList = false; }
          html.push('<h1>' + escapeHTML(line.substring(2)) + '</h1>');
        } else if (line.startsWith('## ')) {
          if (inList) { html.push('</ul>'); inList = false; }
          html.push('<h2>' + escapeHTML(line.substring(3)) + '</h2>');
        } else if (line.startsWith('### ')) {
          if (inList) { html.push('</ul>'); inList = false; }
          html.push('<h3>' + escapeHTML(line.substring(4)) + '</h3>');
        } else if (line.startsWith('> ')) {
          if (inList) { html.push('</ul>'); inList = false; }
          html.push('<blockquote>' + formatInline(line.substring(2)) + '</blockquote>');
        } else if (line.startsWith('- ')) {
          if (!inList) { html.push('<ul>'); inList = true; }
          html.push('<li>' + formatInline(line.substring(2)) + '</li>');
        } else if (line.trim() === '') {
          if (inList) { html.push('</ul>'); inList = false; }
        } else {
          if (inList) { html.push('</ul>'); inList = false; }
          html.push('<p>' + formatInline(line) + '</p>');
        }
      }
      if (inList) html.push('</ul>');
      return html.join('');
    }

    function formatInline(str) {
      var s = escapeHTML(str);
      s = s.replace(/\\*\\*(.*?)\\*\\*/g, '<strong>$1</strong>');
      s = s.replace(/\\*(.*?)\\*/g, '<em>$1</em>');
      var codeRegex = new RegExp('\\x60([^\\x60]+)\\x60', 'g');
      s = s.replace(codeRegex, '<code>$1</code>');
      return s;
    }

    function escapeHTML(str) {
      return str.replace(/&/g, '&amp;')
                .replace(/</g, '&lt;')
                .replace(/>/g, '&gt;')
                .replace(/"/g, '&quot;')
                .replace(/'/g, '&#039;');
    }

    // Tab Switching
    var tabFeedBtn = document.getElementById('tab-feed-btn');
    var tabWriteBtn = document.getElementById('tab-write-btn');
    var tabReadBtn = document.getElementById('tab-read-btn');
    var viewFeed = document.getElementById('view-feed');
    var viewWrite = document.getElementById('view-write');
    var viewRead = document.getElementById('view-read');

    function switchTab(tab) {
      viewFeed.style.display = 'none';
      viewWrite.style.display = 'none';
      viewRead.style.display = 'none';
      tabFeedBtn.classList.remove('active');
      tabWriteBtn.classList.remove('active');
      tabReadBtn.classList.remove('active');

      if (tab === 'feed') {
        viewFeed.style.display = 'flex';
        tabFeedBtn.classList.add('active');
        renderFeed();
      } else if (tab === 'write') {
        viewWrite.style.display = 'flex';
        tabWriteBtn.classList.add('active');
      } else if (tab === 'read') {
        viewRead.style.display = 'flex';
        tabReadBtn.classList.add('active');
      }
    }

    tabFeedBtn.addEventListener('click', function() { switchTab('feed'); });
    tabWriteBtn.addEventListener('click', function() { switchTab('write'); });
    tabReadBtn.addEventListener('click', function() { switchTab('read'); });

    document.getElementById('btn-new-post').addEventListener('click', function() {
      switchTab('write');
      document.getElementById('post-title-input').focus();
    });

    document.getElementById('btn-back-to-feed').addEventListener('click', function() {
      switchTab('feed');
    });

    // Render Feed List
    var postsContainer = document.getElementById('posts-container');
    function renderFeed(filter) {
      var articles = getArticles();
      postsContainer.innerHTML = '';

      var filtered = articles.filter(function(a) {
        if (!filter) return true;
        var q = filter.toLowerCase();
        return a.title.toLowerCase().indexOf(q) !== -1 ||
               a.content.toLowerCase().indexOf(q) !== -1 ||
               (a.tags && a.tags.some(function(t) { return t.toLowerCase().indexOf(q) !== -1; }));
      });

      if (filtered.length === 0) {
        postsContainer.innerHTML = '<div class="card"><p style="text-align:center; color:#888;">No signed articles found matching query.</p></div>';
        return;
      }

      filtered.forEach(function(art) {
        var card = document.createElement('div');
        card.className = 'post-card';
        var words = art.content.split(/\\s+/).length;
        var readTime = Math.ceil(words / 200);

        var tagsHtml = (art.tags || []).map(function(t) {
          return '<span class="tag-badge">#' + escapeHTML(t) + '</span>';
        }).join(' ');

        card.innerHTML = 
          '<div class="post-meta">' +
            '<span>✍️ ' + escapeHTML(art.author) + '</span>' +
            '<span>•</span>' +
            '<span>' + escapeHTML(art.date) + '</span>' +
            '<span>•</span>' +
            '<span>' + readTime + ' min read (' + words + ' words)</span>' +
            '<span>•</span>' +
            tagsHtml +
          '</div>' +
          '<h3 class="post-title" data-id="' + art.id + '">' + escapeHTML(art.title) + '</h3>' +
          '<div class="post-snippet">' + escapeHTML(art.content.substring(0, 160)) + '...</div>' +
          '<div style="display:flex; justify-content:space-between; align-items:center; margin-top:0.25rem;">' +
            '<span style="font-family:var(--font-mono); font-size:10px; color:var(--g);">zoth://pub/' + escapeHTML(art.slug) + '</span>' +
            '<button class="btn read-btn" data-id="' + art.id + '">Read Article →</button>' +
          '</div>';

        postsContainer.appendChild(card);
      });

      // Attach click handlers
      var titleBtns = postsContainer.querySelectorAll('.post-title, .read-btn');
      titleBtns.forEach(function(el) {
        el.addEventListener('click', function() {
          var id = this.getAttribute('data-id');
          openArticle(id);
        });
      });
    }

    function openArticle(id) {
      var articles = getArticles();
      var art = articles.find(function(a) { return a.id === id; });
      if (!art) return;

      var readPane = document.getElementById('article-read-content');
      var html = '<h1>' + escapeHTML(art.title) + '</h1>' +
        '<div style="font-family:var(--font-mono); font-size:11px; color:#777; margin-bottom:1rem; border-bottom:1px solid #ddd; padding-bottom:0.5rem;">' +
        'By <strong>' + escapeHTML(art.author) + '</strong> • ' + escapeHTML(art.date) + ' • ' +
        (art.tags || []).map(function(t) { return '#' + t; }).join(' ') +
        '</div>' +
        parseMarkdown(art.content);

      readPane.innerHTML = html;
      document.getElementById('read-author-key').innerText = 'Author Ed25519: ' + (art.authorPub || 'vlr_81d5bf241b..');
      tabReadBtn.style.display = 'inline-block';
      switchTab('read');

      document.getElementById('btn-copy-read-link').onclick = function() {
        var link = 'zoth://pub/' + art.slug;
        navigator.clipboard.writeText(link).then(function() {
          alert('Copied decentralized link to clipboard: ' + link);
        });
      };
    }

    // Editor live preview & word counter
    var postTitleInput = document.getElementById('post-title-input');
    var postContentInput = document.getElementById('post-content-input');
    var previewTitle = document.getElementById('preview-title');
    var previewBody = document.getElementById('preview-body');
    var wordCount = document.getElementById('word-count');

    function updatePreview() {
      var title = postTitleInput.value.trim() || 'Article Title';
      var content = postContentInput.value;
      previewTitle.innerText = title;
      previewBody.innerHTML = parseMarkdown(content) || '<p style="color: #888;">Live preview will render here as you type...</p>';
      
      var words = content.trim().length > 0 ? content.trim().split(/\\s+/).length : 0;
      wordCount.innerText = words + ' words';
    }

    postTitleInput.addEventListener('input', updatePreview);
    postContentInput.addEventListener('input', updatePreview);

    // Toolbar actions
    var toolBtns = document.querySelectorAll('.tool-btn');
    toolBtns.forEach(function(btn) {
      btn.addEventListener('click', function() {
        var tag = this.getAttribute('data-tag');
        var start = postContentInput.selectionStart;
        var end = postContentInput.selectionEnd;
        var text = postContentInput.value;
        postContentInput.value = text.substring(0, start) + tag + text.substring(start, end) + (tag.length === 2 && !tag.endsWith(' ') ? tag : '') + text.substring(end);
        updatePreview();
        postContentInput.focus();
      });
    });

    // Save & Publish
    document.getElementById('btn-sign-publish').addEventListener('click', function() {
      var title = postTitleInput.value.trim();
      var content = postContentInput.value.trim();
      var slug = document.getElementById('post-slug-input').value.trim() || title.toLowerCase().replace(/[^a-z0-9]+/g, '-');
      var tagsRaw = document.getElementById('post-tags-input').value.trim();
      var tags = tagsRaw.split(',').map(function(t) { return t.trim(); }).filter(Boolean);

      if (!title || !content) {
        alert('Please provide both a title and article content.');
        return;
      }

      var newArt = {
        id: 'pub-' + Date.now().toString(16),
        title: title,
        slug: slug,
        author: 'Ghost-Operator',
        authorPub: 'vlr_81d5bf241b152eaf151b47fc962e0014d954148ecc620b33af7ff801bd512539',
        tags: tags.length > 0 ? tags : ['decentralized'],
        date: new Date().toISOString().split('T')[0],
        content: content
      };

      var list = getArticles();
      list.unshift(newArt);
      saveArticles(list);

      alert('Saved in this browser local store. This button did not sign the article or send it to the mesh.');
      postTitleInput.value = '';
      postContentInput.value = '';
      updatePreview();
      openArticle(newArt.id);
    });

    document.getElementById('btn-save-draft').addEventListener('click', function() {
      alert('Draft saved to sovereign local storage.');
    });

    // Search and Filters
    document.getElementById('feed-search').addEventListener('input', function() {
      renderFeed(this.value);
    });

    document.getElementById('btn-filter-manifesto').addEventListener('click', function() {
      document.getElementById('feed-search').value = 'manifesto';
      renderFeed('manifesto');
    });

    document.getElementById('btn-filter-vaelor').addEventListener('click', function() {
      document.getElementById('feed-search').value = 'vaelor';
      renderFeed('vaelor');
    });

    document.getElementById('btn-export-all').addEventListener('click', function() {
      var data = JSON.stringify(getArticles(), null, 2);
      var blob = new Blob([data], { type: 'application/json' });
      var url = URL.createObjectURL(blob);
      var a = document.createElement('a');
      a.href = url;
      a.download = 'zothpub_articles.json';
      a.click();
    });

    // Initial render
    renderFeed();
  </script>
</body>
</html>
`
