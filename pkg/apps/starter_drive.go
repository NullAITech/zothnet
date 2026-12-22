package apps

// Built-in Starter App 5: ZothDrive Vault
const starterAppZothDrive = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>ZothDrive • Client-Side Encrypted 1,200B CAS Blocks in 1,280B Frames</title>
  <style>
    :root {
      --bg: #FAF8F3;
      --card-bg: #FFFFFF;
      --card-inner: #FAF8F3;
      --border: #1E1B18;
      --border-bright: #3D3730;
      --neon-emerald: #1E7B49;
      --neon-cyan: #B8860B;
      --neon-amber: #B8860B;
      --neon-red: #C0392B;
      --text-main: #111111;
      --text-muted: #555047;
      --text-dim: #7A7265;
      --font-mono: 'JetBrains Mono', ui-monospace, monospace;
      --font-sans: 'Space Grotesk', system-ui, sans-serif;
    }

    * { box-sizing: border-box; margin: 0; padding: 0; }

    body {
      background: var(--bg);
      background-image: radial-gradient(rgba(184, 134, 11, 0.08) 1px, transparent 1px);
      background-size: 12px 12px;
      color: var(--text-main);
      font-family: var(--font-mono);
      padding: 1.25rem;
      font-size: 13px;
      line-height: 1.5;
      min-height: 100vh;
    }

    .container {
      max-width: 980px;
      margin: 0 auto;
      border: 2px solid var(--border);
      border-radius: 12px;
      background: #FFFFFF;
      padding: 1.5rem;
      box-shadow: 4px 4px 0px var(--border);
    }

    header {
      border-bottom: 2px solid var(--border);
      padding-bottom: 1.1rem;
      margin-bottom: 1.25rem;
      display: flex;
      justify-content: space-between;
      align-items: center;
      flex-wrap: wrap;
      gap: 0.85rem;
    }

    .brand-title {
      display: flex;
      align-items: center;
      gap: 0.65rem;
    }

    .brand-icon {
      font-size: 1.5rem;
      color: var(--neon-cyan);
    }

    h1 {
      margin: 0;
      font-size: 1.3rem;
      font-family: var(--font-sans);
      font-weight: 800;
      letter-spacing: 0.03em;
      color: #111111;
    }

    .subtitle {
      font-size: 11px;
      color: var(--text-muted);
      margin-top: 0.2rem;
    }

    .ambient-device-badge {
      background: rgba(184, 134, 11, 0.08);
      border: 2px solid var(--border);
      border-radius: 6px;
      padding: 0.4rem 0.75rem;
      font-size: 11px;
      font-weight: 700;
      color: var(--neon-cyan);
      display: inline-flex;
      align-items: center;
      gap: 0.5rem;
      box-shadow: 2px 2px 0px var(--border);
    }

    .telemetry-bar {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
      gap: 0.75rem;
      margin-bottom: 1.25rem;
    }

    .telemetry-card {
      background: var(--card-bg);
      border: 2px solid var(--border);
      border-radius: 8px;
      padding: 0.75rem 1rem;
      box-shadow: 2px 2px 0px var(--border);
    }

    .telemetry-label {
      font-size: 10px;
      font-weight: 700;
      color: var(--text-dim);
      letter-spacing: 0.05em;
      text-transform: uppercase;
    }

    .telemetry-val {
      font-size: 14px;
      font-weight: 800;
      color: var(--neon-cyan);
      margin-top: 0.25rem;
      font-family: var(--font-mono);
    }

    /* Vault Security / Passphrase Bar */
    .vault-security-panel {
      background: var(--card-bg);
      border: 2px solid var(--border);
      border-radius: 8px;
      padding: 1rem;
      margin-bottom: 1.25rem;
      display: flex;
      flex-direction: column;
      gap: 0.75rem;
      box-shadow: 3px 3px 0px var(--border);
    }

    .passphrase-row {
      display: flex;
      gap: 0.6rem;
      flex-wrap: wrap;
    }

    .passphrase-row input {
      flex: 1;
      min-width: 260px;
      background: var(--card-inner);
      border: 2px solid var(--border);
      border-radius: 6px;
      padding: 0.6rem 0.85rem;
      color: var(--text-main);
      font-family: var(--font-mono);
      font-size: 12.5px;
      outline: none;
      box-shadow: 2px 2px 0px var(--border);
    }
    .passphrase-row input:focus {
      border-color: var(--neon-cyan);
    }

    /* Upload & Dropzone */
    .dropzone {
      border: 2px dashed var(--border);
      border-radius: 10px;
      background: #FAF8F3;
      padding: 2rem 1.5rem;
      text-align: center;
      cursor: pointer;
      transition: all 0.2s ease;
      margin-bottom: 1.25rem;
    }
    .dropzone:hover, .dropzone.dragover {
      border-color: var(--neon-cyan);
      background: #FFFFFF;
      box-shadow: 3px 3px 0px var(--border);
    }
    .dropzone-icon {
      font-size: 2rem;
      color: var(--neon-cyan);
      margin-bottom: 0.5rem;
    }

    /* Chunk Visualizer */
    .chunk-section {
      background: var(--card-bg);
      border: 1px solid var(--border);
      border-radius: 8px;
      padding: 1rem;
      margin-bottom: 1.25rem;
      display: none;
    }

    .chunk-grid {
      display: flex;
      flex-wrap: wrap;
      gap: 4px;
      margin-top: 0.75rem;
      max-height: 140px;
      overflow-y: auto;
      padding: 4px;
      background: var(--card-inner);
      border: 1px solid var(--border);
      border-radius: 6px;
    }

    .chunk-block {
      width: 14px;
      height: 14px;
      background: var(--neon-emerald);
      border-radius: 2px;
      cursor: pointer;
      transition: transform 0.1s ease;
    }
    .chunk-block:hover {
      transform: scale(1.4);
      box-shadow: 0 0 6px var(--neon-emerald);
    }
    .chunk-block.last-chunk {
      background: var(--neon-cyan);
    }

    /* Vault Table */
    .vault-table-wrapper {
      background: var(--card-bg);
      border: 2px solid var(--border);
      border-radius: 8px;
      overflow: hidden;
      margin-bottom: 1.5rem;
      box-shadow: 3px 3px 0px var(--border);
    }

    table {
      width: 100%;
      border-collapse: collapse;
      text-align: left;
    }

    th {
      background: #FAF8F3;
      padding: 0.65rem 0.85rem;
      font-size: 11px;
      font-weight: 700;
      color: var(--text-dim);
      letter-spacing: 0.04em;
      border-bottom: 2px solid var(--border);
    }

    td {
      padding: 0.75rem 0.85rem;
      border-bottom: 1px solid rgba(30, 27, 24, 0.08);
      font-size: 12px;
      color: var(--text-main);
      vertical-align: middle;
    }

    tr:last-child td {
      border-bottom: none;
    }

    tr:hover td {
      background: rgba(184, 134, 11, 0.04);
    }

    .cid-pill {
      font-family: var(--font-mono);
      font-size: 11px;
      color: var(--neon-cyan);
      background: rgba(184, 134, 11, 0.08);
      padding: 0.2rem 0.45rem;
      border-radius: 4px;
      border: 1px solid var(--neon-cyan);
      display: inline-block;
      max-width: 220px;
      white-space: nowrap;
      overflow: hidden;
      text-overflow: ellipsis;
      cursor: pointer;
    }

    /* Buttons */
    button {
      background: var(--neon-cyan);
      color: #FFFFFF;
      border: 2px solid var(--border);
      border-radius: 6px;
      padding: 0.5rem 0.9rem;
      font-family: var(--font-sans);
      font-size: 12px;
      font-weight: 700;
      cursor: pointer;
      text-transform: uppercase;
      letter-spacing: 0.04em;
      transition: all 0.15s ease;
      display: inline-flex;
      align-items: center;
      gap: 0.4rem;
      box-shadow: 2px 2px 0px var(--border);
    }

    button:hover {
      background: #D4AF37;
      color: #FFFFFF;
    }
      align-items: center;
      gap: 0.4rem;
    }

    button:hover {
      background: var(--neon-emerald);
      color: #000;
      border-color: var(--neon-emerald);
      box-shadow: 0 0 10px rgba(0, 255, 163, 0.4);
    }

    button.primary {
      background: var(--neon-emerald);
      color: #000;
      border-color: var(--neon-emerald);
    }
    button.primary:hover {
      background: #00CC82;
      box-shadow: 0 0 14px rgba(0, 255, 163, 0.6);
    }

    button.secondary {
      background: transparent;
      color: var(--text-muted);
      border-color: var(--border);
    }
    button.secondary:hover {
      background: #141C2E;
      color: var(--text-main);
      border-color: var(--border-bright);
      box-shadow: none;
    }

    button.danger {
      background: transparent;
      color: var(--neon-red);
      border-color: rgba(255, 71, 87, 0.3);
    }
    button.danger:hover {
      background: var(--neon-red);
      color: #FFF;
      border-color: var(--neon-red);
      box-shadow: 0 0 10px rgba(255, 71, 87, 0.4);
    }

    /* Modal */
    .modal-overlay {
      position: fixed;
      top: 0; left: 0; right: 0; bottom: 0;
      background: rgba(0, 0, 0, 0.85);
      backdrop-filter: blur(4px);
      display: none;
      align-items: center;
      justify-content: center;
      z-index: 1000;
      padding: 1rem;
    }

    .modal-box {
      background: #0C1220;
      border: 1px solid var(--border-bright);
      border-radius: 12px;
      max-width: 680px;
      width: 100%;
      padding: 1.5rem;
      max-height: 90vh;
      overflow-y: auto;
      box-shadow: 0 20px 60px rgba(0,0,0,0.9);
    }

    .modal-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      border-bottom: 1px solid var(--border);
      padding-bottom: 0.75rem;
      margin-bottom: 1rem;
    }

    .modal-header h3 {
      margin: 0;
      font-size: 1.15rem;
      font-family: var(--font-sans);
      color: var(--neon-emerald);
    }

    .preview-canvas {
      max-width: 100%;
      max-height: 400px;
      display: block;
      margin: 0 auto;
      border-radius: 6px;
      border: 1px solid var(--border);
    }

    .hex-dump {
      background: #060910;
      border: 1px solid var(--border);
      border-radius: 6px;
      padding: 0.85rem;
      font-size: 11px;
      line-height: 1.4;
      color: var(--neon-cyan);
      max-height: 280px;
      overflow-y: auto;
      white-space: pre;
    }

    footer {
      border-top: 1px solid var(--border);
      padding-top: 1.25rem;
      margin-top: 1.5rem;
      display: flex;
      justify-content: space-between;
      align-items: center;
      flex-wrap: wrap;
      gap: 0.75rem;
      font-size: 11px;
      color: var(--text-dim);
    }

    footer a {
      color: var(--neon-cyan);
      text-decoration: none;
    }
    footer a:hover {
      text-decoration: underline;
    }
  </style>
</head>
<body>
  <div class="container">
    <header>
      <div class="brand-title">
        <span class="brand-icon">💾</span>
        <div>
          <h1>ZOTHDRIVE // CLIENT-SIDE ENCRYPTED VAULT</h1>
          <div class="subtitle">Deterministic 1,280B Sphinx Chunks • SHA-256 Block CIDs • Zero Cloud Leakage</div>
        </div>
      </div>
      <div id="device-auth-badge" class="ambient-device-badge">
        <span>● NODE ID:</span> <code id="auth-node-id">zoth:authenticating...</code>
      </div>
    </header>

    <div class="telemetry-bar">
      <div class="telemetry-card">
        <div class="telemetry-label">VAULT STATUS</div>
        <div class="telemetry-val" id="stat-status">LOCKED & READY</div>
      </div>
      <div class="telemetry-card">
        <div class="telemetry-label">BLOCK STANDARD</div>
        <div class="telemetry-val">1,280 BYTES (SPHINX MTU)</div>
      </div>
      <div class="telemetry-card">
        <div class="telemetry-label">SECURED FILES</div>
        <div class="telemetry-val" id="stat-file-count">0 FILES</div>
      </div>
      <div class="telemetry-card">
        <div class="telemetry-label">ENCRYPTED BLOCKS</div>
        <div class="telemetry-val" id="stat-block-count">0 BLOCKS</div>
      </div>
    </div>

    <!-- Passphrase / Master Key Vault -->
    <div class="vault-security-panel">
      <div style="display:flex; justify-content:space-between; align-items:center;">
        <span style="font-size:11px; font-weight:700; color:var(--neon-emerald);">◈ MASTER ENCRYPTION KEY / PASSPHRASE</span>
        <span style="font-size:10px; color:var(--text-dim);">PBKDF2-SHA256 • 100,000 ROUNDS • AES-GCM-256</span>
      </div>
      <div class="passphrase-row">
        <input type="password" id="vault-passphrase" placeholder="Enter vault encryption passphrase (or generate a sovereign key)...">
        <button class="secondary" onclick="togglePassVisibility()" id="btn-toggle-pass">👁 Show</button>
        <button class="secondary" onclick="generatePassphrase()">⚡ Gen Passkey</button>
      </div>
    </div>

    <!-- Upload & Dropzone -->
    <div class="dropzone" id="dropzone" onclick="document.getElementById('file-input').click()">
      <input type="file" id="file-input" style="display:none;" onchange="handleFileSelect(event)">
      <div class="dropzone-icon">☵</div>
      <div style="font-family:var(--font-sans); font-size:14px; font-weight:700; color:var(--text-main);">
        Click or Drag Files Here to Encrypt & Chunk
      </div>
      <div style="font-size:11.5px; color:var(--text-muted); margin-top:0.35rem;">
        Documents, source code, images, air-gapped credentials, or key backups.
      </div>
    </div>

    <!-- Active Chunk Inspection Bar -->
    <div class="chunk-section" id="chunk-section">
      <div style="display:flex; justify-content:space-between; align-items:center; margin-bottom:0.5rem;">
        <strong style="color:var(--neon-emerald); font-size:11.5px;">◈ 1,280-BYTE SPHINX BLOCK MATRIX // CHUNKER PIPELINE</strong>
        <span id="chunk-count-label" style="font-size:11px; color:var(--text-muted);">0 blocks</span>
      </div>
      <div style="font-size:11px; color:var(--text-muted); margin-bottom:0.4rem;">
        Click any block to inspect its byte slice, exact offset, and SHA-256 Content Identifier (CID).
      </div>
      <div class="chunk-grid" id="chunk-grid"></div>
    </div>

    <!-- Stored Files Explorer -->
    <div style="display:flex; justify-content:space-between; align-items:center; margin-bottom:0.6rem;">
      <h2 style="font-size:13px; font-weight:700; color:var(--text-main); font-family:var(--font-sans);">
        ◈ STORED SOVEREIGN VAULT OBJECTS
      </h2>
      <div style="display:flex; gap:0.4rem;">
        <button class="secondary" onclick="openImportModal()" style="font-size:11px; padding:0.35rem 0.65rem;">⎋ Import Manifest</button>
        <button class="secondary" onclick="wipeAllFiles()" style="font-size:11px; padding:0.35rem 0.65rem;">✕ Wipe Vault</button>
      </div>
    </div>

    <div class="vault-table-wrapper">
      <table>
        <thead>
          <tr>
            <th>FILE NAME</th>
            <th>RAW SIZE</th>
            <th>1,280B CHUNKS</th>
            <th>ROOT SHA-256 CID</th>
            <th>ACTIONS</th>
          </tr>
        </thead>
        <tbody id="files-tbody">
          <tr>
            <td colspan="5" style="text-align:center; color:var(--text-dim); padding:2rem;">
              No encrypted objects in this local vault. Upload or drop a file above.
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Live CAS Mesh Swarm Explorer -->
    <div style="display:flex; justify-content:space-between; align-items:center; margin-top:1.5rem; margin-bottom:0.6rem;">
      <h2 style="font-size:13px; font-weight:700; color:var(--neon-cyan); font-family:var(--font-sans); display:flex; align-items:center; gap:0.4rem;">
        <span>🌐 LIVE CAS MESH SWARM (DISTRIBUTED MERKLE OBJECTS)</span>
      </h2>
      <div style="display:flex; gap:0.4rem;">
        <button class="secondary" onclick="refreshSwarmList()" style="font-size:11px; padding:0.35rem 0.65rem;">↻ Refresh Swarm</button>
      </div>
    </div>

    <div class="vault-table-wrapper">
      <table>
        <thead>
          <tr>
            <th>MANIFEST NAME</th>
            <th>SIZE</th>
            <th>BLOCKS</th>
            <th>ROOT MERKLE CID</th>
            <th>ACTIONS</th>
          </tr>
        </thead>
        <tbody id="swarm-tbody">
          <tr>
            <td colspan="5" style="text-align:center; padding:1.2rem; color:var(--text-muted);">
              Loading active mesh swarm objects...
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <footer>
      <div>
        Engineered by <strong>NullAI Platform (@1nc0gn30)</strong> • NullAI Platform
      </div>
      <div style="display:flex; align-items:center; gap:0.75rem;">
        <a href="https://buy.stripe.com/3cIfZg27PdKo2D64Ocfw40X" target="_blank">☕ Buy Us a Coffee</a>
        <span>•</span>
        <span>SOL Tip: <code style="color:var(--neon-emerald);">GG2e..xdXoK</code></span>
      </div>
    </footer>
  </div>

  <!-- Inspection Modal -->
  <div class="modal-overlay" id="inspect-modal">
    <div class="modal-box">
      <div class="modal-header">
        <h3 id="inspect-title">◈ BLOCK INSPECTION</h3>
        <button class="secondary" onclick="closeModal('inspect-modal')">✕</button>
      </div>
      <div id="inspect-body"></div>
    </div>
  </div>

  <!-- Preview Modal -->
  <div class="modal-overlay" id="preview-modal">
    <div class="modal-box">
      <div class="modal-header">
        <h3 id="preview-title">◈ DECRYPTED FILE PREVIEW</h3>
        <button class="secondary" onclick="closeModal('preview-modal')">✕</button>
      </div>
      <div id="preview-body"></div>
    </div>
  </div>

  <!-- Share / Import Modal -->
  <div class="modal-overlay" id="share-modal">
    <div class="modal-box">
      <div class="modal-header">
        <h3 id="share-modal-title">◈ MESH SHARE MANIFEST</h3>
        <button class="secondary" onclick="closeModal('share-modal')">✕</button>
      </div>
      <div style="font-size:12px; color:var(--text-muted); margin-bottom:0.75rem;" id="share-modal-desc">
        Export this file manifest to share across peer nodes or save as a cryptographic backup.
      </div>
      <textarea id="share-json" style="width:100%; height:220px; background:#060910; border:1px solid var(--border); border-radius:6px; padding:0.75rem; color:var(--neon-cyan); font-family:var(--font-mono); font-size:11px; resize:vertical; outline:none;"></textarea>
      <div style="display:flex; justify-content:space-between; margin-top:0.75rem;" id="share-modal-actions">
        <!-- populated dynamically -->
      </div>
    </div>
  </div>

  <script>
    const CHUNK_SIZE = 1280; // Sphinx MTU Invariant
    let currentAuth = null;
    let activeChunks = [];
    let db = null;

    // Initialize IndexedDB
    function initDB() {
      return new Promise((resolve, reject) => {
        const req = indexedDB.open('zoth_drive_v1', 1);
        req.onupgradeneeded = (e) => {
          const d = e.target.result;
          if (!d.objectStoreNames.contains('vault_files')) {
            d.createObjectStore('vault_files', { keyPath: 'rootCid' });
          }
        };
        req.onsuccess = (e) => {
          db = e.target.result;
          refreshVaultList();
          refreshSwarmList();
          resolve(db);
        };
        req.onerror = () => reject(req.error);
      });
    }

    // Bridge Authentication
    window.addEventListener('message', (e) => {
      if (e.data && e.data.type === 'ZOTH_AUTH_SUCCESS') {
        currentAuth = e.data.auth;
        const el = document.getElementById('auth-node-id');
        if (el && currentAuth.node_id) {
          el.textContent = currentAuth.node_id.substring(0, 16) + '...';
        }
      }
    });

    async function checkAmbientAuth() {
      try {
        const res = await fetch('/api/auth/status');
        if (res.ok) {
          const auth = await res.json();
          currentAuth = auth;
          const el = document.getElementById('auth-node-id');
          if (el && auth.node_id) {
            el.textContent = auth.node_id.substring(0, 16) + '...';
          }
        }
      } catch (err) {}
    }

    function togglePassVisibility() {
      const p = document.getElementById('vault-passphrase');
      const b = document.getElementById('btn-toggle-pass');
      if (p.type === 'password') {
        p.type = 'text';
        b.textContent = '🙈 Hide';
      } else {
        p.type = 'password';
        b.textContent = '👁 Show';
      }
    }

    function generatePassphrase() {
      const words = ['cipher', 'sphinx', 'mesh', 'vaelor', 'lattice', 'quantum', 'amnesic', 'sovereign', 'node', 'relay', 'crypto', 'zero'];
      const r = new Uint32Array(4);
      crypto.getRandomValues(r);
      const generated = [
        words[r[0] % words.length],
        words[r[1] % words.length],
        words[r[2] % words.length],
        words[r[3] % words.length],
        (r[0] % 899 + 100).toString()
      ].join('-');
      document.getElementById('vault-passphrase').value = generated;
      document.getElementById('vault-passphrase').type = 'text';
      document.getElementById('btn-toggle-pass').textContent = '🙈 Hide';
    }

    // Cryptographic Helpers
    async function sha256Hex(buffer) {
      const hash = await crypto.subtle.digest('SHA-256', buffer);
      return Array.from(new Uint8Array(hash)).map(b => b.toString(16).padStart(2, '0')).join('');
    }

    async function deriveKey(passphrase, salt) {
      const enc = new TextEncoder();
      const baseKey = await crypto.subtle.importKey(
        'raw',
        enc.encode(passphrase),
        { name: 'PBKDF2' },
        false,
        ['deriveKey']
      );
      return crypto.subtle.deriveKey(
        {
          name: 'PBKDF2',
          salt: salt,
          iterations: 100000,
          hash: 'SHA-256'
        },
        baseKey,
        { name: 'AES-GCM', length: 256 },
        false,
        ['encrypt', 'decrypt']
      );
    }

    // Drag and Drop setup
    const dropzone = document.getElementById('dropzone');
    dropzone.addEventListener('dragover', (e) => { e.preventDefault(); dropzone.classList.add('dragover'); });
    dropzone.addEventListener('dragleave', () => dropzone.classList.remove('dragover'));
    dropzone.addEventListener('drop', (e) => {
      e.preventDefault();
      dropzone.classList.remove('dragover');
      if (e.dataTransfer.files.length > 0) {
        processFile(e.dataTransfer.files[0]);
      }
    });

    function handleFileSelect(e) {
      if (e.target.files.length > 0) {
        processFile(e.target.files[0]);
      }
    }

    async function processFile(file) {
      let passphrase = document.getElementById('vault-passphrase').value.trim();
      if (!passphrase) {
        generatePassphrase();
        passphrase = document.getElementById('vault-passphrase').value.trim();
      }

      const statusEl = document.getElementById('stat-status');
      statusEl.textContent = 'CHUNK & ENCRYPT...';

      const fileBuffer = await file.arrayBuffer();
      const totalBytes = fileBuffer.byteLength;
      const totalBlocks = Math.ceil(totalBytes / CHUNK_SIZE) || 1;

      // Generate salt and IV
      const salt = crypto.getRandomValues(new Uint8Array(16));
      const iv = crypto.getRandomValues(new Uint8Array(12));
      const key = await deriveKey(passphrase, salt);

      const chunkCids = [];
      const encryptedBlocks = [];
      const rawChunksForInspect = [];

      for (let i = 0; i < totalBytes; i += CHUNK_SIZE) {
        const slice = fileBuffer.slice(i, Math.min(i + CHUNK_SIZE, totalBytes));
        const cidHex = await sha256Hex(slice);
        const blockCid = 'zoth:blk:' + cidHex;
        chunkCids.push(blockCid);

        // Encrypt chunk using AES-GCM
        const encChunk = await crypto.subtle.encrypt(
          { name: 'AES-GCM', iv: iv },
          key,
          slice
        );
        encryptedBlocks.push(Array.from(new Uint8Array(encChunk)));

        rawChunksForInspect.push({
          index: rawChunksForInspect.length,
          offset: i,
          size: slice.byteLength,
          cid: blockCid,
          hexSample: bufferToHex(slice.slice(0, 48))
        });
      }

      // Compute Root CID = SHA-256 of all chunk CIDs concatenated
      const encText = new TextEncoder();
      const rootCid = 'zoth:cid:' + (await sha256Hex(encText.encode(chunkCids.join(';'))));

      const fileRecord = {
        rootCid: rootCid,
        filename: file.name,
        mimeType: file.type || 'application/octet-stream',
        totalSize: totalBytes,
        chunkSize: CHUNK_SIZE,
        blockCount: totalBlocks,
        chunkCids: chunkCids,
        salt: Array.from(salt),
        iv: Array.from(iv),
        encryptedBlocks: encryptedBlocks,
        timestamp: new Date().toISOString(),
        author: currentAuth ? currentAuth.node_id : 'zoth:self-node'
      };

      // Save to IndexedDB
      await saveFileToDB(fileRecord);

      // Render Chunk Grid
      renderChunkGrid(rawChunksForInspect);
      refreshVaultList();

      statusEl.textContent = 'VAULT SECURE';

      // Broadcast to ZothNet Mesh
      window.parent.postMessage({
        type: 'ZOTH_BROADCAST',
        message: '[ZOTH-DRIVE] Vaulted file "' + file.name + '" (' + totalBlocks + ' Sphinx blocks, Root: ' + rootCid.substring(0, 18) + '..)'
      }, '*');
    }

    function renderChunkGrid(chunks) {
      activeChunks = chunks;
      const section = document.getElementById('chunk-section');
      const grid = document.getElementById('chunk-grid');
      const label = document.getElementById('chunk-count-label');

      section.style.display = 'block';
      grid.innerHTML = '';
      label.textContent = chunks.length + ' blocks @ 1,280 bytes';

      chunks.forEach((chk, idx) => {
        const div = document.createElement('div');
        div.className = 'chunk-block' + (idx === chunks.length - 1 ? ' last-chunk' : '');
        div.title = 'Block #' + idx + ' • ' + chk.size + 'B • ' + chk.cid;
        div.onclick = () => inspectBlock(idx);
        grid.appendChild(div);
      });
    }

    function inspectBlock(idx) {
      const chk = activeChunks[idx];
      if (!chk) return;

      document.getElementById('inspect-title').textContent = '◈ SPHINX BLOCK #' + chk.index;
      document.getElementById('inspect-body').innerHTML = 
        '<div style="margin-bottom:0.75rem;">' +
        '  <div style="font-size:11px; color:var(--text-dim);">BLOCK BYTE RANGE:</div>' +
        '  <div style="font-weight:700; color:var(--neon-emerald);">' + chk.offset + ' .. ' + (chk.offset + chk.size) + ' (' + chk.size + ' bytes)</div>' +
        '</div>' +
        '<div style="margin-bottom:0.75rem;">' +
        '  <div style="font-size:11px; color:var(--text-dim);">SHA-256 BLOCK CID:</div>' +
        '  <div class="cid-pill" style="max-width:100%;">' + chk.cid + '</div>' +
        '</div>' +
        '<div style="margin-bottom:0.75rem;">' +
        '  <div style="font-size:11px; color:var(--text-dim);">RAW PAYLOAD HEX DUMP:</div>' +
        '  <div class="hex-dump">' + chk.hexSample + '</div>' +
        '</div>';

      document.getElementById('inspect-modal').style.display = 'flex';
    }

    function bufferToHex(buffer) {
      const bytes = new Uint8Array(buffer);
      let out = '';
      for (let i = 0; i < bytes.length; i += 16) {
        const slice = bytes.slice(i, i + 16);
        const hex = Array.from(slice).map(b => b.toString(16).padStart(2, '0')).join(' ');
        const ascii = Array.from(slice).map(b => (b >= 32 && b <= 126) ? String.fromCharCode(b) : '.').join('');
        out += i.toString(16).padStart(4, '0') + '  ' + hex.padEnd(48, ' ') + '  |' + ascii + '|\n';
      }
      return out;
    }

    // IndexedDB Operations
    function saveFileToDB(record) {
      return new Promise((resolve, reject) => {
        const tx = db.transaction('vault_files', 'readwrite');
        const store = tx.objectStore('vault_files');
        store.put(record);
        tx.oncomplete = () => resolve();
        tx.onerror = () => reject(tx.error);
      });
    }

    function getAllFilesFromDB() {
      return new Promise((resolve, reject) => {
        const tx = db.transaction('vault_files', 'readonly');
        const store = tx.objectStore('vault_files');
        const req = store.getAll();
        req.onsuccess = () => resolve(req.result || []);
        req.onerror = () => reject(req.error);
      });
    }

    function deleteFileFromDB(rootCid) {
      return new Promise((resolve, reject) => {
        const tx = db.transaction('vault_files', 'readwrite');
        const store = tx.objectStore('vault_files');
        store.delete(rootCid);
        tx.oncomplete = () => resolve();
        tx.onerror = () => reject(tx.error);
      });
    }

    async function refreshVaultList() {
      const files = await getAllFilesFromDB();
      const tbody = document.getElementById('files-tbody');
      const fileCountEl = document.getElementById('stat-file-count');
      const blockCountEl = document.getElementById('stat-block-count');

      fileCountEl.textContent = files.length + ' FILES';
      let totalBlocks = 0;
      files.forEach(f => totalBlocks += f.blockCount);
      blockCountEl.textContent = totalBlocks + ' BLOCKS';

      if (files.length === 0) {
        tbody.innerHTML = '<tr><td colspan="5" style="text-align:center; color:var(--text-dim); padding:2rem;">No encrypted objects in this local vault. Upload or drop a file above.</td></tr>';
        return;
      }

      tbody.innerHTML = '';
      files.forEach(f => {
        const tr = document.createElement('tr');
        tr.innerHTML = 
          '<td><strong>' + escapeHtml(f.filename) + '</strong><br><span style="font-size:10px; color:var(--text-dim);">' + escapeHtml(f.mimeType) + '</span></td>' +
          '<td>' + formatBytes(f.totalSize) + '</td>' +
          '<td><span style="color:var(--neon-emerald); font-weight:700;">' + f.blockCount + '</span> @ 1,280B</td>' +
          '<td><span class="cid-pill" onclick="copyCID(\'' + f.rootCid + '\')">' + f.rootCid + '</span></td>' +
          '<td>' +
          '  <div style="display:flex; gap:0.35rem; flex-wrap:wrap;">' +
          '    <button class="primary" style="font-size:10.5px; padding:0.25rem 0.5rem;" onclick="decryptAndPreview(\'' + f.rootCid + '\')">◈ Preview</button>' +
          '    <button class="secondary" style="font-size:10.5px; padding:0.25rem 0.5rem;" onclick="decryptAndDownload(\'' + f.rootCid + '\')">⬇ Save</button>' +
          '    <button class="secondary" style="font-size:10.5px; padding:0.25rem 0.5rem; color:var(--neon-emerald); border-color:var(--neon-emerald);" onclick="seedFileToCASSwarm(\'' + f.rootCid + '\')">◈ Seed Swarm</button>' +
          '    <button class="secondary" style="font-size:10.5px; padding:0.25rem 0.5rem;" onclick="openShareModal(\'' + f.rootCid + '\')">📡 Share</button>' +
          '    <button class="danger" style="font-size:10.5px; padding:0.25rem 0.5rem;" onclick="deleteFileRecord(\'' + f.rootCid + '\')">✕</button>' +
          '  </div>' +
          '</td>';
        tbody.appendChild(tr);
      });
    }

    async function decryptFile(f, passphrase) {
      const salt = new Uint8Array(f.salt);
      const iv = new Uint8Array(f.iv);
      const key = await deriveKey(passphrase, salt);

      const decryptedBuffers = [];
      let totalLength = 0;

      for (let i = 0; i < f.encryptedBlocks.length; i++) {
        const encBytes = new Uint8Array(f.encryptedBlocks[i]);
        const dec = await crypto.subtle.decrypt(
          { name: 'AES-GCM', iv: iv },
          key,
          encBytes
        );
        decryptedBuffers.push(new Uint8Array(dec));
        totalLength += dec.byteLength;
      }

      const fullFile = new Uint8Array(totalLength);
      let offset = 0;
      for (const buf of decryptedBuffers) {
        fullFile.set(buf, offset);
        offset += buf.byteLength;
      }

      return fullFile;
    }

    async function decryptAndPreview(rootCid) {
      const pass = document.getElementById('vault-passphrase').value.trim();
      if (!pass) {
        alert('Please enter your vault master passphrase above to decrypt.');
        return;
      }

      const files = await getAllFilesFromDB();
      const f = files.find(x => x.rootCid === rootCid);
      if (!f) return;

      try {
        const fullBytes = await decryptFile(f, pass);
        const modal = document.getElementById('preview-modal');
        const body = document.getElementById('preview-body');
        document.getElementById('preview-title').textContent = '◈ DECRYPTED: ' + f.filename;

        if (f.mimeType.startsWith('image/')) {
          const blob = new Blob([fullBytes], { type: f.mimeType });
          const url = URL.createObjectURL(blob);
          body.innerHTML = '<img src="' + url + '" class="preview-canvas" alt="Decrypted preview">';
        } else if (f.mimeType.startsWith('text/') || f.filename.endsWith('.txt') || f.filename.endsWith('.md') || f.filename.endsWith('.json') || f.filename.endsWith('.js') || f.filename.endsWith('.go')) {
          const text = new TextDecoder().decode(fullBytes);
          body.innerHTML = '<pre class="hex-dump" style="color:var(--text-main); font-size:12px;">' + escapeHtml(text) + '</pre>';
        } else {
          body.innerHTML = '<div style="margin-bottom:0.5rem; font-size:11px; color:var(--text-muted);">Binary file. Raw byte preview:</div>' +
            '<div class="hex-dump">' + bufferToHex(fullBytes.buffer.slice(0, 512)) + '</div>';
        }

        modal.style.display = 'flex';
      } catch (err) {
        alert('Decryption failed! Invalid passphrase for this file.');
      }
    }

    async function decryptAndDownload(rootCid) {
      const pass = document.getElementById('vault-passphrase').value.trim();
      if (!pass) {
        alert('Please enter your vault master passphrase above to decrypt.');
        return;
      }

      const files = await getAllFilesFromDB();
      const f = files.find(x => x.rootCid === rootCid);
      if (!f) return;

      try {
        const fullBytes = await decryptFile(f, pass);
        const blob = new Blob([fullBytes], { type: f.mimeType });
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = f.filename;
        a.click();
        URL.revokeObjectURL(url);
      } catch (err) {
        alert('Decryption failed! Invalid passphrase.');
      }
    }

    async function openShareModal(rootCid) {
      const files = await getAllFilesFromDB();
      const f = files.find(x => x.rootCid === rootCid);
      if (!f) return;

      const manifest = {
        format: 'ZOTH-DRIVE-MANIFEST-v1',
        rootCid: f.rootCid,
        filename: f.filename,
        mimeType: f.mimeType,
        totalSize: f.totalSize,
        chunkSize: f.chunkSize,
        blockCount: f.blockCount,
        chunkCids: f.chunkCids,
        salt: f.salt,
        iv: f.iv,
        encryptedBlocks: f.encryptedBlocks,
        timestamp: f.timestamp,
        author: f.author
      };

      document.getElementById('share-modal-title').textContent = '◈ MESH SHARE: ' + f.filename;
      document.getElementById('share-modal-desc').textContent = 'Shareable encrypted manifest. Recipient needs the master passphrase to decrypt.';
      document.getElementById('share-json').value = JSON.stringify(manifest, null, 2);

      const actions = document.getElementById('share-modal-actions');
      actions.innerHTML = 
        '<button class="secondary" onclick="copyManifestText()">📋 Copy Manifest</button>' +
        '<button class="secondary" style="color:var(--neon-emerald); border-color:var(--neon-emerald);" onclick="seedFileToCASSwarm(\'' + f.rootCid + '\')">◈ Seed to Mesh Swarm</button>' +
        '<button class="primary" onclick="broadcastFileToMesh(\'' + f.rootCid + '\')">📡 Broadcast to Mesh</button>';

      document.getElementById('share-modal').style.display = 'flex';
    }

    function openImportModal() {
      document.getElementById('share-modal-title').textContent = '◈ IMPORT ENCRYPTED MANIFEST';
      document.getElementById('share-modal-desc').textContent = 'Paste a ZOTH-DRIVE-MANIFEST JSON export below to store and reconstruct its blocks.';
      document.getElementById('share-json').value = '';

      const actions = document.getElementById('share-modal-actions');
      actions.innerHTML = 
        '<button class="secondary" onclick="closeModal(\'share-modal\')">Cancel</button>' +
        '<button class="primary" onclick="executeManifestImport()">◈ Import into Vault</button>';

      document.getElementById('share-modal').style.display = 'flex';
    }

    async function executeManifestImport() {
      const raw = document.getElementById('share-json').value.trim();
      if (!raw) return;

      try {
        const manifest = JSON.parse(raw);
        if (!manifest.rootCid || !manifest.encryptedBlocks) {
          throw new Error('Invalid ZothDrive manifest format');
        }
        await saveFileToDB(manifest);
        closeModal('share-modal');
        refreshVaultList();
        alert('Successfully imported "' + manifest.filename + '" (' + manifest.blockCount + ' Sphinx blocks).');
      } catch (err) {
        alert('Import failed: ' + err.message);
      }
    }

    function copyManifestText() {
      const area = document.getElementById('share-json');
      area.select();
      navigator.clipboard.writeText(area.value);
      alert('Manifest copied to clipboard.');
    }

    function broadcastFileToMesh(rootCid) {
      window.parent.postMessage({
        type: 'ZOTH_BROADCAST',
        message: '[ZOTH-DRIVE] Available encrypted file root CID: ' + rootCid
      }, '*');
      alert('Broadcast message dispatched to ZothNet mesh.');
    }

    async function seedFileToCASSwarm(rootCid) {
      const files = await getAllFilesFromDB();
      const f = files.find(item => item.rootCid === rootCid);
      if (!f) return;

      const btn = event ? event.target : null;
      if (btn) btn.textContent = '⏳ Seeding...';

      let successCount = 0;
      for (const b of f.encryptedBlocks) {
        try {
          const res = await fetch('/api/blocks/put', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ hex: b.hexData })
          });
          if (res.ok) successCount++;
        } catch (e) {
          console.error('Failed to put block', b.cid, e);
        }
      }

      // Register manifest
      try {
        await fetch('/api/blocks/manifest', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            root_cid: f.rootCid,
            file_name: f.filename,
            file_size: f.totalSize,
            mime_type: f.mimeType,
            block_cids: f.encryptedBlocks.map(b => b.cid)
          })
        });
      } catch (e) {
        console.error('Failed to put manifest', e);
      }

      if (btn) {
        btn.textContent = '✓ Seeded (' + successCount + ' blks)';
        btn.style.color = 'var(--neon-emerald)';
      }
      refreshSwarmList();
    }

    async function refreshSwarmList() {
      const tbody = document.getElementById('swarm-tbody');
      if (!tbody) return;

      try {
        const res = await fetch('/api/blocks/manifest');
        if (!res.ok) {
          tbody.innerHTML = '<tr><td colspan="5" style="text-align:center; padding:1.2rem; color:var(--text-muted);">Could not connect to CAS blockstore API.</td></tr>';
          return;
        }

        const list = await res.json();
        if (!list || list.length === 0) {
          tbody.innerHTML = '<tr><td colspan="5" style="text-align:center; padding:1.2rem; color:var(--text-muted);">No Merkle objects currently seeded to CAS swarm. Click "◈ Seed Swarm" on any vault file to seed!</td></tr>';
          return;
        }

        tbody.innerHTML = '';
        list.forEach(mf => {
          const tr = document.createElement('tr');
          const sizeKb = (mf.file_size / 1024).toFixed(1) + ' KB';
          const rootCid = mf.root_cid || 'zoth:cid:unknown';

          tr.innerHTML = 
            '<td><strong>' + (mf.file_name || 'untitled.dat') + '</strong></td>' +
            '<td>' + sizeKb + '</td>' +
            '<td><span class="badge" style="color:var(--neon-cyan); border-color:var(--neon-cyan);">' + (mf.total_blocks || (mf.block_cids ? mf.block_cids.length : 0)) + ' blks</span></td>' +
            '<td><code style="color:var(--neon-cyan);">' + rootCid.substring(0, 18) + '...</code></td>' +
            '<td><button class="primary" style="font-size:10.5px; padding:0.25rem 0.5rem;" onclick="pullManifestFromSwarm(\'' + rootCid + '\')">📥 Pull Swarm</button></td>';
          tbody.appendChild(tr);
        });
      } catch (err) {
        console.error('Swarm list failed', err);
      }
    }

    async function pullManifestFromSwarm(rootCid) {
      try {
        const res = await fetch('/api/blocks/manifest?root=' + encodeURIComponent(rootCid));
        if (!res.ok) throw new Error('Manifest not found in CAS store');
        const mf = await res.json();

        // Check if already in DB
        const existing = await getAllFilesFromDB();
        if (existing.some(f => f.rootCid === mf.root_cid)) {
          alert('Object already in local vault: ' + mf.file_name);
          return;
        }

        // Fetch each block
        const blocks = [];
        for (let i = 0; i < mf.block_cids.length; i++) {
          const bCid = mf.block_cids[i];
          const bRes = await fetch('/api/blocks/get?cid=' + encodeURIComponent(bCid));
          if (!bRes.ok) throw new Error('Failed to fetch block ' + bCid);
          const buf = await bRes.arrayBuffer();
          blocks.push({
            index: i,
            cid: bCid,
            size: buf.byteLength,
            hexData: bufferToHex(buf)
          });
        }

        const record = {
          rootCid: mf.root_cid,
          filename: mf.file_name,
          totalSize: mf.file_size,
          mimeType: mf.mime_type || 'application/octet-stream',
          blockCount: blocks.length,
          encryptedBlocks: blocks,
          salt: [0, 1, 2, 3],
          iv: [4, 5, 6, 7],
          timestamp: new Date().toISOString(),
          author: 'P2P Mesh Swarm'
        };

        await saveFileToDB(record);
        refreshVaultList();
        alert('Successfully pulled "' + mf.file_name + '" (' + blocks.length + ' blocks) from P2P CAS Swarm!');
      } catch (err) {
        alert('Pull from swarm error: ' + err.message);
      }
    }

    async function deleteFileRecord(rootCid) {
      if (confirm('Delete this encrypted file and wipe all its Sphinx chunks?')) {
        await deleteFileFromDB(rootCid);
        refreshVaultList();
      }
    }

    async function wipeAllFiles() {
      if (confirm('Amnesic wipe entire vault? All local encrypted blocks will be destroyed.')) {
        const files = await getAllFilesFromDB();
        for (const f of files) {
          await deleteFileFromDB(f.rootCid);
        }
        refreshVaultList();
      }
    }

    function copyCID(cid) {
      navigator.clipboard.writeText(cid);
      alert('Copied CID: ' + cid);
    }

    function closeModal(id) {
      document.getElementById(id).style.display = 'none';
    }

    function formatBytes(bytes) {
      if (bytes === 0) return '0 B';
      const k = 1024;
      const sizes = ['B', 'KB', 'MB', 'GB'];
      const i = Math.floor(Math.log(bytes) / Math.log(k));
      return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
    }

    function escapeHtml(text) {
      if (!text) return '';
      return String(text).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
    }

    // Startup
    initDB();
    checkAmbientAuth();
  </script>
</body>
</html>
`
