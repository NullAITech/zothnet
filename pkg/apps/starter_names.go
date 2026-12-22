package apps

// Built-in Starter App 9: ZNS Sovereign Name Service
const starterAppNames = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>ZNS • Sovereign Name Service (.zoth)</title>
  <style>
    :root {
      --bg: #FAF8F3;
      --surface: #FFFFFF;
      --surface-2: #FAF8F3;
      --surface-3: #EFECE4;
      --border: #1E1B18;
      --border-bright: #3D3730;
      --neon-emerald: #1E7B49;
      --neon-cyan: #B8860B;
      --neon-amber: #B8860B;
      --neon-purple: #9A6F0B;
      --neon-pink: #C0392B;
      --text-main: #111111;
      --text-muted: #555047;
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
    }

    .wrapper {
      max-width: 960px;
      margin: 0 auto;
      border: 2px solid var(--border);
      border-radius: 12px;
      background: #FFFFFF;
      padding: 1.5rem;
      box-shadow: 4px 4px 0px var(--border);
    }

    header {
      border-bottom: 2px solid var(--border);
      padding-bottom: 1.25rem;
      margin-bottom: 1.5rem;
      display: flex;
      justify-content: space-between;
      align-items: center;
      flex-wrap: wrap;
      gap: 1rem;
    }

    .brand-title {
      display: flex;
      align-items: center;
      gap: 0.6rem;
    }

    .brand-icon {
      font-size: 1.75rem;
      color: var(--neon-cyan);
    }

    h1 {
      margin: 0;
      font-size: 1.35rem;
      font-family: var(--font-sans);
      font-weight: 800;
      letter-spacing: 0.02em;
      color: #111111;
    }

    .tagline {
      font-size: 11px;
      color: var(--text-muted);
      margin-top: 0.2rem;
    }

    .badge-pill {
      background: rgba(184, 134, 11, 0.1);
      border: 2px solid var(--border);
      border-radius: 6px;
      padding: 0.35rem 0.75rem;
      font-size: 11px;
      font-weight: 700;
      color: var(--neon-cyan);
      display: inline-flex;
      align-items: center;
      gap: 0.4rem;
      box-shadow: 2px 2px 0px var(--border);
    }

    .tabs {
      display: flex;
      gap: 0.5rem;
      border-bottom: 1px solid var(--border);
      margin-bottom: 1.5rem;
    }

    .tab-btn {
      background: transparent;
      border: none;
      border-bottom: 2px solid transparent;
      color: var(--text-muted);
      font-family: var(--font-sans);
      font-size: 13px;
      font-weight: 700;
      padding: 0.6rem 1rem;
      cursor: pointer;
      display: flex;
      align-items: center;
      gap: 0.4rem;
      transition: all 0.15s ease;
    }

    .tab-btn:hover {
      color: var(--text-main);
    }

    .tab-btn.active {
      color: var(--neon-cyan);
      border-bottom-color: var(--neon-cyan);
    }

    .tab-content {
      display: none;
    }
    .tab-content.active {
      display: block;
    }

    .card {
      background: var(--surface);
      border: 2px solid var(--border);
      border-radius: 8px;
      padding: 1.25rem;
      margin-bottom: 1.25rem;
      box-shadow: 3px 3px 0px var(--border);
    }

    .card-title {
      font-family: var(--font-sans);
      font-size: 14px;
      font-weight: 700;
      color: var(--text-main);
      margin-bottom: 0.5rem;
      display: flex;
      align-items: center;
      justify-content: space-between;
    }

    .card-subtitle {
      font-size: 11.5px;
      color: var(--text-muted);
      margin-bottom: 1rem;
      line-height: 1.4;
    }

    .search-box {
      display: flex;
      gap: 0.5rem;
      margin-bottom: 1rem;
    }

    input[type="text"] {
      flex: 1;
      background: #FFFFFF;
      border: 2px solid var(--border);
      border-radius: 6px;
      color: var(--text-main);
      font-family: var(--font-mono);
      font-size: 13px;
      padding: 0.65rem 0.85rem;
      outline: none;
      box-shadow: 2px 2px 0px var(--border);
      transition: border-color 0.15s ease;
    }
    input[type="text"]:focus {
      border-color: var(--neon-cyan);
    }

    button {
      background: var(--neon-cyan);
      color: #FFFFFF;
      border: 2px solid var(--border);
      border-radius: 6px;
      padding: 0.65rem 1.1rem;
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

    button.secondary {
      background: #FFFFFF;
      color: var(--text-main);
      border-color: var(--border);
    }
    button.secondary:hover {
      background: var(--surface-2);
      color: var(--text-main);
      border-color: var(--border);
    }

    button.emerald {
      background: var(--neon-emerald);
      border-color: var(--border);
      color: #FFFFFF;
    }
    button.emerald:hover {
      background: #27ae60;
      color: #FFFFFF;
    }

    .preset-chips {
      display: flex;
      flex-wrap: wrap;
      gap: 0.4rem;
      margin-top: 0.5rem;
      margin-bottom: 1rem;
    }

    .preset-chip {
      background: #090F1C;
      border: 1px solid var(--border);
      border-radius: 4px;
      padding: 0.25rem 0.55rem;
      font-size: 11px;
      color: var(--text-muted);
      cursor: pointer;
      transition: all 0.15s ease;
    }
    .preset-chip:hover {
      border-color: var(--neon-cyan);
      color: var(--neon-cyan);
    }

    .result-card {
      background: #070B14;
      border: 1px solid var(--border-bright);
      border-radius: 8px;
      padding: 1rem;
      margin-top: 1rem;
      display: none;
    }

    .result-row {
      display: flex;
      justify-content: space-between;
      align-items: center;
      padding: 0.4rem 0;
      border-bottom: 1px solid rgba(255, 255, 255, 0.05);
      font-size: 12px;
    }
    .result-row:last-child {
      border-bottom: none;
    }
    .result-key {
      color: var(--text-muted);
      font-weight: 600;
    }
    .result-val {
      font-family: var(--font-mono);
      color: var(--neon-cyan);
    }

    table {
      width: 100%;
      border-collapse: collapse;
      font-size: 12px;
      margin-top: 0.75rem;
    }

    th {
      text-align: left;
      padding: 0.6rem 0.75rem;
      background: #090E1A;
      color: var(--text-muted);
      font-family: var(--font-sans);
      font-weight: 700;
      border-bottom: 1px solid var(--border);
    }

    td {
      padding: 0.65rem 0.75rem;
      border-bottom: 1px solid var(--border);
      font-family: var(--font-mono);
    }

    tr:hover td {
      background: rgba(0, 229, 255, 0.03);
    }

    .badge-system {
      background: rgba(176, 38, 255, 0.15);
      border: 1px solid var(--neon-purple);
      color: var(--neon-purple);
      border-radius: 4px;
      padding: 0.15rem 0.45rem;
      font-size: 10px;
      font-weight: 700;
    }

    .badge-verified {
      background: rgba(0, 255, 163, 0.15);
      border: 1px solid var(--neon-emerald);
      color: var(--neon-emerald);
      border-radius: 4px;
      padding: 0.15rem 0.45rem;
      font-size: 10px;
      font-weight: 700;
    }

    .notice {
      background: #0B111F;
      border: 1px solid var(--border);
      border-left: 3px solid var(--neon-cyan);
      border-radius: 6px;
      padding: 0.75rem 1rem;
      margin-bottom: 1.25rem;
      font-size: 11.5px;
      color: var(--text-muted);
    }
    .notice strong { color: var(--neon-cyan); }

    .receipt-box {
      background: #060912;
      border: 1px solid var(--neon-emerald);
      border-radius: 8px;
      padding: 1rem;
      margin-top: 1rem;
      font-size: 11.5px;
      display: none;
    }

    footer {
      margin-top: 1.5rem;
      border-top: 1px solid var(--border);
      padding-top: 1rem;
      display: flex;
      justify-content: space-between;
      align-items: center;
      font-size: 11px;
      color: var(--text-muted);
    }
  </style>
</head>
<body>
  <div class="wrapper">
    <header>
      <div class="brand-title">
        <span class="brand-icon">🏷️</span>
        <div>
          <h1>ZNS • SOVEREIGN NAME SERVICE</h1>
          <div class="tagline">Decentralized .zoth Naming • Cryptographic Ed25519 Domain Claims • GossipSub Sync</div>
        </div>
      </div>
      <div class="badge-pill">
        <span>● REGISTRY:</span> <strong>ONLINE</strong>
      </div>
    </header>

    <div class="notice">
      <strong>SOVEREIGN RESOLUTION:</strong> Every .zoth domain is cryptographically anchored by its owner's Ed25519 signing key and gossiped peer-to-peer across the #names topic. Zero ICANN centralized registrars, zero subscription fees.
    </div>

    <div class="tabs">
      <button class="tab-btn active" onclick="switchTab('lookup')">🔍 Lookup & Resolve</button>
      <button class="tab-btn" onclick="switchTab('claim')">◈ Claim .zoth Domain</button>
      <button class="tab-btn" onclick="switchTab('directory')">📋 Domain Directory</button>
    </div>

    <!-- TAB 1: LOOKUP -->
    <div id="tab-lookup" class="tab-content active">
      <div class="card">
        <div class="card-title">
          <span>Resolve Sovereign .zoth Domain</span>
        </div>
        <div class="card-subtitle">
          Query any registered .zoth domain or alias across the local Kademlia DHT and GossipSub name cache.
        </div>

        <div class="search-box">
          <input type="text" id="lookup-input" placeholder="e.g. store.zoth, wallet.zoth, radio.zoth, or alias" onkeydown="if(event.key==='Enter') executeLookup()">
          <button onclick="executeLookup()">Resolve Domain</button>
        </div>

        <div class="preset-chips">
          <span style="font-size:11px; color:var(--text-muted); margin-right:0.3rem; align-self:center;">Try:</span>
          <div class="preset-chip" onclick="quickLookup('store.zoth')">store.zoth</div>
          <div class="preset-chip" onclick="quickLookup('drive.zoth')">drive.zoth</div>
          <div class="preset-chip" onclick="quickLookup('radio.zoth')">radio.zoth</div>
          <div class="preset-chip" onclick="quickLookup('chat.zoth')">chat.zoth</div>
          <div class="preset-chip" onclick="quickLookup('wallet.zoth')">wallet.zoth</div>
          <div class="preset-chip" onclick="quickLookup('dht.zoth')">dht.zoth</div>
        </div>

        <div class="result-card" id="lookup-result">
          <div class="result-row">
            <span class="result-key">DOMAIN:</span>
            <span class="result-val" id="res-domain" style="font-weight:700;">-</span>
          </div>
          <div class="result-row">
            <span class="result-key">TARGET ROUTE:</span>
            <span class="result-val" id="res-route">-</span>
          </div>
          <div class="result-row">
            <span class="result-key">NODE ID:</span>
            <span class="result-val" id="res-node-id">-</span>
          </div>
          <div class="result-row">
            <span class="result-key">OWNER SIGN PUB:</span>
            <span class="result-val" id="res-owner-pub" style="font-size:11px;">-</span>
          </div>
          <div class="result-row">
            <span class="result-key">AUTHORITY:</span>
            <span class="result-val" id="res-authority">-</span>
          </div>
          <div style="margin-top:0.75rem; display:flex; justify-content:flex-end; gap:0.5rem;">
            <button class="emerald" id="btn-open-route" onclick="openResolvedRoute()">🚀 Open In Browser</button>
          </div>
        </div>
      </div>
    </div>

    <!-- TAB 2: CLAIM -->
    <div id="tab-claim" class="tab-content">
      <div class="card">
        <div class="card-title">
          <span>Claim Sovereign .zoth Domain</span>
        </div>
        <div class="card-subtitle">
          Anchor a human-readable domain to your node identity. Signs the claim with your device's Ed25519 key and broadcasts to the #names mesh channel.
        </div>

        <div style="display:flex; flex-direction:column; gap:0.85rem;">
          <div>
            <label style="display:block; font-size:11px; color:var(--text-muted); margin-bottom:0.35rem; font-weight:700;">DOMAIN NAME PREFIX (1-32 ALPHANUMERIC):</label>
            <div style="display:flex; align-items:center;">
              <input type="text" id="claim-name" placeholder="my-awesome-domain" oninput="updateClaimPreview()" style="border-top-right-radius:0; border-bottom-right-radius:0;">
              <span style="background:#141E34; border:1px solid var(--border-bright); border-left:none; padding:0.65rem 0.85rem; border-top-right-radius:6px; border-bottom-right-radius:6px; color:var(--neon-cyan); font-weight:700;">.zoth</span>
            </div>
            <div id="claim-preview" style="font-size:11px; color:var(--neon-cyan); margin-top:0.3rem;">Target: my-awesome-domain.zoth</div>
          </div>

          <div>
            <label style="display:block; font-size:11px; color:var(--text-muted); margin-bottom:0.35rem; font-weight:700;">TARGET ROUTE OR APPLICATION:</label>
            <input type="text" id="claim-route" placeholder="zoth://radar" value="zoth://radar">
            <div class="preset-chips">
              <div class="preset-chip" onclick="setClaimRoute('zoth://radar')">Radar Shell</div>
              <div class="preset-chip" onclick="setClaimRoute('zoth://storefront')">Storefront</div>
              <div class="preset-chip" onclick="setClaimRoute('zoth://zoth-drive')">ZothDrive</div>
              <div class="preset-chip" onclick="setClaimRoute('zoth://zoth-radio')">ZothRadio</div>
              <div class="preset-chip" onclick="setClaimRoute('zoth://zoth-chat')">ZothChat</div>
              <div class="preset-chip" onclick="setClaimRoute('zoth://zoth-wallet')">ZothWallet</div>
            </div>
          </div>

          <div style="margin-top:0.5rem;">
            <button class="emerald" onclick="submitDomainClaim()" style="padding:0.75rem 1.25rem;">◈ Cryptographically Sign & Claim Domain</button>
          </div>
        </div>

        <div class="receipt-box" id="claim-receipt">
          <strong style="color:var(--neon-emerald); font-size:12px;">◈ DOMAIN CLAIM REGISTERED & BROADCAST TO #names</strong>
          <div id="receipt-body" style="margin-top:0.5rem; line-height:1.6;"></div>
        </div>
      </div>
    </div>

    <!-- TAB 3: DIRECTORY -->
    <div id="tab-directory" class="tab-content">
      <div class="card">
        <div class="card-title">
          <span>Registered Sovereign .zoth Domains</span>
          <button class="secondary" onclick="fetchDirectory()" style="padding:0.3rem 0.6rem; font-size:11px;">↻ Refresh</button>
        </div>
        <div class="card-subtitle">
          Active domain records synchronized across the local registry and mesh peers.
        </div>

        <div style="overflow-x:auto;">
          <table>
            <thead>
              <tr>
                <th>DOMAIN</th>
                <th>TARGET ROUTE</th>
                <th>AUTHORITY</th>
                <th>OWNER PUB</th>
                <th>ACTION</th>
              </tr>
            </thead>
            <tbody id="directory-tbody">
              <tr>
                <td colspan="5" style="text-align:center; color:var(--text-muted); padding:1rem;">Loading sovereign domains...</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <footer>
      <div>NullAI Platform (@1nc0gn30) • Sovereign Mesh Infrastructure</div>
      <div>100% Free & Open Access • Zero Paywalls</div>
    </footer>
  </div>

  <script>
    let activeRoute = 'zoth://radar';

    function switchTab(tabId) {
      document.querySelectorAll('.tab-btn').forEach(btn => btn.classList.remove('active'));
      document.querySelectorAll('.tab-content').forEach(c => c.classList.remove('active'));

      if (tabId === 'lookup') {
        document.querySelectorAll('.tab-btn')[0].classList.add('active');
        document.getElementById('tab-lookup').classList.add('active');
      } else if (tabId === 'claim') {
        document.querySelectorAll('.tab-btn')[1].classList.add('active');
        document.getElementById('tab-claim').classList.add('active');
      } else if (tabId === 'directory') {
        document.querySelectorAll('.tab-btn')[2].classList.add('active');
        document.getElementById('tab-directory').classList.add('active');
        fetchDirectory();
      }
    }

    function quickLookup(domain) {
      document.getElementById('lookup-input').value = domain;
      executeLookup();
    }

    async function executeLookup() {
      const q = document.getElementById('lookup-input').value.trim();
      if (!q) return;

      try {
        const res = await fetch('/api/resolve?name=' + encodeURIComponent(q));
        const box = document.getElementById('lookup-result');
        if (!res.ok) {
          box.style.display = 'block';
          document.getElementById('res-domain').textContent = q + (q.endsWith('.zoth') ? '' : '.zoth');
          document.getElementById('res-route').textContent = 'UNCLAIMED / NOT FOUND';
          document.getElementById('res-node-id').textContent = '-';
          document.getElementById('res-owner-pub').textContent = '-';
          document.getElementById('res-authority').innerHTML = '<span style="color:var(--neon-amber);">● AVAILABLE TO CLAIM</span>';
          document.getElementById('btn-open-route').style.display = 'none';
          return;
        }

        const data = await res.json();
        box.style.display = 'block';
        document.getElementById('res-domain').textContent = data.domain;
        document.getElementById('res-route').textContent = data.target_route;
        document.getElementById('res-node-id').textContent = data.node_id || 'zoth:ambient';
        document.getElementById('res-owner-pub').textContent = data.owner_pub || 'genesis';
        activeRoute = data.target_route;

        if (data.is_system) {
          document.getElementById('res-authority').innerHTML = '<span class="badge-system">● GENESIS SYSTEM ROUTE</span>';
        } else {
          document.getElementById('res-authority').innerHTML = '<span class="badge-verified">● VERIFIED ED25519 HOLDER</span>';
        }
        document.getElementById('btn-open-route').style.display = 'inline-flex';
      } catch (err) {
        console.error('Lookup failed', err);
      }
    }

    function openResolvedRoute() {
      if (window.parent && window.parent.navigateTo) {
        window.parent.navigateTo(activeRoute);
      } else {
        window.location.href = activeRoute;
      }
    }

    function updateClaimPreview() {
      const val = document.getElementById('claim-name').value.trim().toLowerCase();
      document.getElementById('claim-preview').textContent = 'Target: ' + (val ? val : '...') + '.zoth';
    }

    function setClaimRoute(route) {
      document.getElementById('claim-route').value = route;
    }

    async function submitDomainClaim() {
      const name = document.getElementById('claim-name').value.trim();
      const route = document.getElementById('claim-route').value.trim();
      if (!name) {
        alert('Please enter a domain prefix to claim');
        return;
      }

      try {
        const res = await fetch('/api/names', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ domain: name, target_route: route })
        });

        const data = await res.json();
        const receipt = document.getElementById('claim-receipt');
        if (!res.ok) {
          receipt.style.display = 'block';
          receipt.style.borderColor = 'var(--neon-pink)';
          document.getElementById('receipt-body').innerHTML = '<span style="color:var(--neon-pink);">CLAIM ERROR:</span> ' + (data.error || 'Unknown error');
          return;
        }

        receipt.style.display = 'block';
        receipt.style.borderColor = 'var(--neon-emerald)';
        document.getElementById('receipt-body').innerHTML = 
          '<div><strong>DOMAIN:</strong> ' + data.domain + '</div>' +
          '<div><strong>TARGET:</strong> ' + data.target_route + '</div>' +
          '<div><strong>OWNER PUB:</strong> ' + data.owner_pub + '</div>' +
          '<div><strong>SIGNATURE:</strong> <code style="color:var(--neon-cyan);">' + (data.signature ? data.signature.substring(0, 32) + '...' : 'signed') + '</code></div>' +
          '<div style="margin-top:0.4rem; color:var(--neon-emerald);">✓ Successfully claimed & announced to mesh topic #names!</div>';
        
        fetchDirectory();
      } catch (err) {
        console.error('Claim failed', err);
      }
    }

    async function fetchDirectory() {
      try {
        const res = await fetch('/api/names');
        if (!res.ok) return;
        const list = await res.json();
        const tbody = document.getElementById('directory-tbody');
        if (!list || list.length === 0) {
          tbody.innerHTML = '<tr><td colspan="5" style="text-align:center; padding:1rem; color:var(--text-muted);">No domains registered yet.</td></tr>';
          return;
        }

        tbody.innerHTML = '';
        list.forEach(rec => {
          const tr = document.createElement('tr');
          const authBadge = rec.is_system 
            ? '<span class="badge-system">GENESIS</span>' 
            : '<span class="badge-verified">PEER</span>';
          
          tr.innerHTML = 
            '<td style="font-weight:700; color:var(--text-main);">' + rec.domain + '</td>' +
            '<td style="color:var(--neon-cyan);">' + rec.target_route + '</td>' +
            '<td>' + authBadge + '</td>' +
            '<td style="color:var(--text-muted); font-size:11px;">' + (rec.owner_pub ? rec.owner_pub.substring(0, 16) + '..' : '-') + '</td>' +
            '<td><button class="secondary" style="padding:0.25rem 0.5rem; font-size:11px;" onclick="navigateToRoute(\'' + rec.target_route + '\')">Open ↗</button></td>';
          tbody.appendChild(tr);
        });
      } catch (err) {
        console.error('Directory fetch failed', err);
      }
    }

    function navigateToRoute(route) {
      if (window.parent && window.parent.navigateTo) {
        window.parent.navigateTo(route);
      } else {
        window.location.href = route;
      }
    }

    // Auto-fetch directory on startup
    fetchDirectory();
  </script>
</body>
</html>
`
