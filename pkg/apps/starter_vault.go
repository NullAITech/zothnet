package apps

// Built-in Starter App 10: ZothVault Sovereign Encrypted Notebook & Password Manager
const starterAppZothVault = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>ZothVault • Client-Side AES-256-GCM Sovereign Vault</title>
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
      max-width: 960px;
      margin: 0 auto;
      display: flex;
      flex-direction: column;
      gap: 1.25rem;
    }

    /* Vault Header */
    .vault-header {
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

    .brand-title {
      display: flex;
      align-items: center;
      gap: 0.65rem;
    }

    .brand-icon {
      font-size: 1.5rem;
      color: var(--g);
    }

    h1 {
      margin: 0;
      font-size: 1.25rem;
      font-family: var(--font-mono);
      font-weight: 800;
      color: var(--text);
    }

    .subtitle {
      font-size: 11px;
      color: var(--text-muted);
      margin-top: 2px;
    }

    .status-badge {
      background: rgba(30, 123, 73, 0.1);
      border: 1.5px solid var(--emerald);
      border-radius: 6px;
      padding: 0.35rem 0.75rem;
      font-size: 11px;
      font-weight: 800;
      font-family: var(--font-mono);
      color: var(--emerald);
      display: inline-flex;
      align-items: center;
      gap: 0.4rem;
    }

    /* Master Key Unlock Card */
    .lock-card {
      background: var(--surface);
      border: 2px solid var(--border);
      border-radius: 12px;
      box-shadow: 4px 4px 0 var(--border);
      padding: 1.5rem;
      text-align: center;
    }

    /* Split Vault Layout */
    .vault-grid {
      display: grid;
      grid-template-columns: 320px 1fr;
      gap: 1.25rem;
    }
    @media (max-width: 768px) {
      .vault-grid { grid-template-columns: 1fr; }
    }

    .vault-sidebar {
      background: var(--surface);
      border: 2px solid var(--border);
      border-radius: 12px;
      box-shadow: 4px 4px 0 var(--border);
      padding: 1rem;
      display: flex;
      flex-direction: column;
      gap: 0.75rem;
      max-height: 70vh;
      overflow-y: auto;
    }

    .sidebar-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      border-bottom: 2px dashed var(--border);
      padding-bottom: 0.5rem;
    }

    .entry-item {
      background: var(--surface-2);
      border: 1.5px solid var(--border);
      border-radius: 8px;
      padding: 0.65rem 0.85rem;
      cursor: pointer;
      transition: all 0.12s ease;
      display: flex;
      justify-content: space-between;
      align-items: center;
    }
    .entry-item:hover {
      background: #FFFFFF;
      border-color: var(--g);
      transform: translate(-1px, -1px);
      box-shadow: 2px 2px 0 var(--border);
    }
    .entry-item.active {
      border-color: var(--g);
      background: #FAF5E8;
      box-shadow: 2.5px 2.5px 0 var(--border);
    }

    .entry-title {
      font-weight: 800;
      font-family: var(--font-mono);
      font-size: 12.5px;
      color: var(--text);
    }
    .entry-cat {
      font-size: 10px;
      color: var(--text-dim);
      margin-top: 2px;
    }

    .vault-editor {
      background: var(--surface);
      border: 2px solid var(--border);
      border-radius: 12px;
      box-shadow: 4px 4px 0 var(--border);
      padding: 1.25rem;
      display: flex;
      flex-direction: column;
      gap: 0.85rem;
    }

    input, textarea, select {
      font-family: var(--font-mono);
      font-size: 12px;
      padding: 0.55rem 0.75rem;
      border: 1.5px solid var(--border);
      border-radius: 6px;
      background: #FAF8F3;
      color: var(--text);
      outline: none;
    }
    input:focus, textarea:focus, select:focus {
      background: #FFFFFF;
      border-color: var(--g);
    }

    button {
      font-family: var(--font-mono);
      font-size: 11.5px;
      font-weight: 800;
      padding: 0.5rem 1rem;
      border-radius: 6px;
      border: 1.5px solid var(--border);
      box-shadow: 2px 2px 0 var(--border);
      cursor: pointer;
      text-transform: uppercase;
      transition: all 0.12s ease;
    }
    button.primary {
      background: var(--g);
      color: #FFFFFF;
    }
    button.primary:hover {
      background: var(--g-light);
      transform: translate(-1px, -1px);
      box-shadow: 3px 3px 0 var(--border);
    }
    button.secondary {
      background: #FFFFFF;
      color: var(--text);
    }
    button.secondary:hover {
      background: #FAF8F3;
      transform: translate(-1px, -1px);
      box-shadow: 3px 3px 0 var(--border);
    }
    button.danger {
      background: var(--crimson);
      color: #FFFFFF;
    }
  </style>
</head>
<body>
  <div class="container">
    
    <!-- Top Header -->
    <div class="vault-header">
      <div class="brand-title">
        <span class="brand-icon">🔐</span>
        <div>
          <h1>ZOTHVAULT // CLIENT-SIDE ENCRYPTED NOTEBOOK</h1>
          <div class="subtitle">AES-256-GCM + PBKDF2 (100k rounds) • Zero-Cloud • Zero Server Storage</div>
        </div>
      </div>
      <div class="status-badge" id="vault-status-badge">
        <span>🔒 VAULT LOCKED</span>
      </div>
    </div>

    <!-- Master Key Unlock View -->
    <div class="lock-card" id="lock-card">
      <div style="font-size:36px; margin-bottom:0.5rem;">🛡️</div>
      <h2 style="font-family:var(--font-mono); font-size:16px; margin-bottom:0.4rem;">Unlock Sovereign Secrets Vault</h2>
      <p style="font-size:12px; color:var(--text-muted); max-width:480px; margin:0 auto 1.25rem auto;">
        Your notes, passwords, and private recovery seeds are encrypted in-memory using WebCrypto AES-GCM. Nothing leaves your browser unencrypted.
      </p>

      <div style="max-width:380px; margin:0 auto; display:flex; flex-direction:column; gap:0.6rem;">
        <input type="password" id="master-pass" placeholder="Enter Master Passphrase..." onkeydown="if(event.key==='Enter')unlockVault()">
        <div style="display:flex; gap:0.5rem;">
          <button type="button" class="primary" onclick="unlockVault()" style="flex:1;">🔓 Unlock Vault</button>
          <button type="button" class="secondary" onclick="generateRandomPass()" style="font-size:10.5px;">🎲 Random Key</button>
        </div>
      </div>
    </div>

    <!-- Unlocked Vault Editor View -->
    <div class="vault-grid" id="vault-grid" style="display:none;">
      
      <!-- Left: Entries List -->
      <div class="vault-sidebar">
        <div class="sidebar-header">
          <span style="font-size:11px; font-weight:800; font-family:var(--font-mono); color:var(--text-dim);">ENTRIES (<span id="entry-count">0</span>)</span>
          <button type="button" class="primary" onclick="newEntry()" style="font-size:10px; padding:0.25rem 0.55rem;">+ New</button>
        </div>
        <input type="text" id="search-entries" placeholder="🔍 Search secret titles..." oninput="filterEntries(this.value)">
        <div id="entries-list" style="display:flex; flex-direction:column; gap:0.5rem;">
          <!-- Populated by JS -->
        </div>
        <button type="button" class="secondary" onclick="lockVault()" style="margin-top:auto; font-size:10.5px;">🔒 Lock Vault</button>
      </div>

      <!-- Right: Entry Editor -->
      <div class="vault-editor">
        <div style="display:flex; justify-content:space-between; align-items:center; gap:0.5rem; flex-wrap:wrap;">
          <input type="text" id="entry-title" placeholder="Secret Title (e.g. Brain Wallet, Signal PIN)" style="flex:1; font-weight:800; font-size:14px;">
          <select id="entry-category">
            <option value="Note">📝 Secure Note</option>
            <option value="Password">🔑 Credential / Key</option>
            <option value="Seed">🌱 Recovery Seed</option>
            <option value="Token">⚡ API Token</option>
          </select>
        </div>

        <textarea id="entry-content" placeholder="Type sensitive notes, recovery phrases, or private keys here..." style="height:280px; font-size:12px; line-height:1.6;"></textarea>

        <div style="display:flex; justify-content:space-between; align-items:center; flex-wrap:wrap; gap:0.5rem;">
          <div style="display:flex; gap:0.4rem;">
            <button type="button" class="primary" onclick="saveCurrentEntry()">💾 Save Encrypted Entry</button>
            <button type="button" class="secondary" onclick="exportEncryptedJSON()">📥 Export JSON</button>
          </div>
          <button type="button" class="danger" onclick="deleteCurrentEntry()">✕ Delete Entry</button>
        </div>
      </div>

    </div>

  </div>

  <script>
    // WebCrypto AES-GCM 256-bit Engine
    let masterKey = null;
    let vaultEntries = [];
    let currentEntryId = null;

    async function deriveKey(passphrase, salt) {
      const enc = new TextEncoder();
      const keyMaterial = await crypto.subtle.importKey(
        'raw', enc.encode(passphrase), { name: 'PBKDF2' }, false, ['deriveKey']
      );
      return crypto.subtle.deriveKey(
        {
          name: 'PBKDF2',
          salt: salt,
          iterations: 100000,
          hash: 'SHA-256'
        },
        keyMaterial,
        { name: 'AES-GCM', length: 256 },
        false,
        ['encrypt', 'decrypt']
      );
    }

    async function encryptData(plainText, key) {
      const enc = new TextEncoder();
      const iv = crypto.getRandomValues(new Uint8Array(12));
      const encrypted = await crypto.subtle.encrypt(
        { name: 'AES-GCM', iv: iv }, key, enc.encode(plainText)
      );
      return {
        iv: Array.from(iv),
        ciphertext: Array.from(new Uint8Array(encrypted))
      };
    }

    async function decryptData(cipherObj, key) {
      const iv = new Uint8Array(cipherObj.iv);
      const data = new Uint8Array(cipherObj.ciphertext);
      const decrypted = await crypto.subtle.decrypt(
        { name: 'AES-GCM', iv: iv }, key, data
      );
      return new TextDecoder().decode(decrypted);
    }

    async function unlockVault() {
      const pass = document.getElementById('master-pass').value.trim();
      if (!pass) return alert('Enter a master passphrase');

      // Salt stored in localStorage or generated fresh
      let saltHex = localStorage.getItem('zoth_vault_salt');
      if (!saltHex) {
        const salt = crypto.getRandomValues(new Uint8Array(16));
        saltHex = Array.from(salt).map(b => b.toString(16).padStart(2, '0')).join('');
        localStorage.setItem('zoth_vault_salt', saltHex);
      }
      const saltBytes = new Uint8Array(saltHex.match(/.{1,2}/g).map(byte => parseInt(byte, 16)));

      try {
        masterKey = await deriveKey(pass, saltBytes);
        const storedCipher = localStorage.getItem('zoth_vault_payload');
        if (storedCipher) {
          const decryptedText = await decryptData(JSON.parse(storedCipher), masterKey);
          vaultEntries = JSON.parse(decryptedText);
        } else {
          // Pre-seed with welcome sovereign note
          vaultEntries = [{
            id: 'genesis-1',
            title: 'Welcome to ZothVault',
            category: 'Note',
            content: 'Your secrets are encrypted with AES-256-GCM using your master passphrase.\n\nZero telemetry. Zero cookies. 100% Client-Side Sovereign Vault.',
            updatedAt: new Date().toISOString()
          }];
          await persistVault();
        }

        document.getElementById('lock-card').style.display = 'none';
        document.getElementById('vault-grid').style.display = 'grid';
        document.getElementById('vault-status-badge').innerHTML = '<span>🔓 VAULT UNLOCKED</span>';
        document.getElementById('vault-status-badge').style.borderColor = 'var(--g)';
        document.getElementById('vault-status-badge').style.color = 'var(--g)';

        renderEntriesList();
        if (vaultEntries.length > 0) selectEntry(vaultEntries[0].id);
      } catch (err) {
        alert('Invalid passphrase or corrupted encrypted vault: ' + err.message);
      }
    }

    function lockVault() {
      masterKey = null;
      vaultEntries = [];
      currentEntryId = null;
      document.getElementById('master-pass').value = '';
      document.getElementById('lock-card').style.display = 'block';
      document.getElementById('vault-grid').style.display = 'none';
      document.getElementById('vault-status-badge').innerHTML = '<span>🔒 VAULT LOCKED</span>';
      document.getElementById('vault-status-badge').style.borderColor = 'var(--crimson)';
      document.getElementById('vault-status-badge').style.color = 'var(--crimson)';
    }

    function renderEntriesList(filter = '') {
      const listEl = document.getElementById('entries-list');
      listEl.innerHTML = '';
      const filtered = vaultEntries.filter(e => e.title.toLowerCase().includes(filter.toLowerCase()));
      document.getElementById('entry-count').textContent = filtered.length;

      filtered.forEach(entry => {
        const item = document.createElement('div');
        item.className = 'entry-item' + (entry.id === currentEntryId ? ' active' : '');
        item.innerHTML = '<div>' +
            '<div class="entry-title">' + escapeHtml(entry.title) + '</div>' +
            '<div class="entry-cat">' + escapeHtml(entry.category) + '</div>' +
          '</div>' +
          '<span style="font-size:10px; color:var(--text-dim);">◈</span>';
        item.onclick = () => selectEntry(entry.id);
        listEl.appendChild(item);
      });
    }

    function selectEntry(id) {
      currentEntryId = id;
      const entry = vaultEntries.find(e => e.id === id);
      if (!entry) return;
      document.getElementById('entry-title').value = entry.title;
      document.getElementById('entry-category').value = entry.category;
      document.getElementById('entry-content').value = entry.content;
      renderEntriesList(document.getElementById('search-entries').value);
    }

    function newEntry() {
      const newId = 'entry-' + Date.now();
      const entry = {
        id: newId,
        title: 'New Secret',
        category: 'Note',
        content: '',
        updatedAt: new Date().toISOString()
      };
      vaultEntries.unshift(entry);
      selectEntry(newId);
    }

    async function saveCurrentEntry() {
      if (!currentEntryId) newEntry();
      const entry = vaultEntries.find(e => e.id === currentEntryId);
      if (!entry) return;
      entry.title = document.getElementById('entry-title').value.trim() || 'Untitled Secret';
      entry.category = document.getElementById('entry-category').value;
      entry.content = document.getElementById('entry-content').value;
      entry.updatedAt = new Date().toISOString();

      await persistVault();
      renderEntriesList(document.getElementById('search-entries').value);
      alert('Entry encrypted and saved into local vault.');
    }

    async function deleteCurrentEntry() {
      if (!currentEntryId) return;
      if (!confirm('Permanently delete this encrypted entry?')) return;
      vaultEntries = vaultEntries.filter(e => e.id !== currentEntryId);
      await persistVault();
      if (vaultEntries.length > 0) selectEntry(vaultEntries[0].id);
      else {
        currentEntryId = null;
        document.getElementById('entry-title').value = '';
        document.getElementById('entry-content').value = '';
        renderEntriesList();
      }
    }

    async function persistVault() {
      if (!masterKey) return;
      const jsonStr = JSON.stringify(vaultEntries);
      const cipherObj = await encryptData(jsonStr, masterKey);
      localStorage.setItem('zoth_vault_payload', JSON.stringify(cipherObj));
    }

    function exportEncryptedJSON() {
      const cipher = localStorage.getItem('zoth_vault_payload');
      const salt = localStorage.getItem('zoth_vault_salt');
      if (!cipher) return alert('No vault data to export');
      const bundle = JSON.stringify({ salt: salt, vault: JSON.parse(cipher) }, null, 2);
      const blob = new Blob([bundle], { type: 'application/json' });
      const a = document.createElement('a');
      a.href = URL.createObjectURL(blob);
      a.download = 'zothvault-backup-' + new Date().toISOString().slice(0, 10) + '.json';
      a.click();
    }

    function generateRandomPass() {
      const chars = 'ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789!@#$%^&*';
      let res = '';
      const arr = crypto.getRandomValues(new Uint8Array(16));
      for (let i = 0; i < 16; i++) {
        res += chars[arr[i] % chars.length];
      }
      document.getElementById('master-pass').value = res;
    }

    function filterEntries(q) {
      renderEntriesList(q);
    }

    function escapeHtml(s) {
      return (s || '').replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
    }
  </script>
</body>
</html>`
