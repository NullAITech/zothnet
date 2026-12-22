package apps

// Built-in Starter App 8: ZothWallet & Vaelor L1 DAG Explorer
const starterAppZothWallet = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>ZothWallet • Feeless Vaelor L1 DAG Explorer</title>
  <style>
    :root {
      --bg: #FAF8F3;
      --surface: #FFFFFF;
      --surface-2: #FAF8F3;
      --surface-3: #EFECE4;
      --border: #1E1B18;
      --border-bright: #3D3730;
      --neon-emerald: #B8860B;
      --neon-cyan: #B8860B;
      --neon-amber: #B8860B;
      --neon-purple: #9A6F0B;
      --neon-crimson: #C0392B;
      --text: #111111;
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

    /* Top Navbar */
    .wallet-header {
      background: var(--surface);
      border: 1.5px solid var(--border);
      border-radius: 12px;
      padding: 1rem 1.25rem;
      display: flex;
      justify-content: space-between;
      align-items: center;
      flex-wrap: wrap;
      gap: 0.75rem;
      box-shadow: 2px 2px 0 var(--border);
    }

    .brand-title {
      display: flex;
      align-items: center;
      gap: 0.65rem;
    }

    .brand-title h1 {
      font-size: 1.25rem;
      font-weight: 800;
      color: var(--text);
      letter-spacing: 0.03em;
    }

    .badge-vaelor {
      background: rgba(184, 134, 11, 0.12);
      border: 1px solid var(--border);
      color: var(--neon-emerald);
      font-family: var(--font-mono);
      font-size: 10px;
      font-weight: 800;
      padding: 0.2rem 0.55rem;
      border-radius: 4px;
    }

    .nav-actions {
      display: flex;
      align-items: center;
      gap: 0.5rem;
      flex-wrap: wrap;
    }

    .btn-pill {
      background: #FFFFFF;
      border: 1.5px solid var(--border);
      color: var(--text);
      font-family: var(--font-mono);
      font-size: 11px;
      padding: 0.35rem 0.75rem;
      border-radius: 6px;
      cursor: pointer;
      display: inline-flex;
      align-items: center;
      gap: 0.4rem;
      transition: all 0.15s ease;
      text-decoration: none;
      box-shadow: 1.5px 1.5px 0 var(--border);
    }

    .btn-pill:hover {
      border-color: var(--neon-cyan);
      color: var(--neon-cyan);
      background: #FAF8F3;
    }

    /* Balance Hero Banner */
    .balance-card {
      background: #FFFFFF;
      border: 1.5px solid var(--border);
      border-radius: 8px;
      padding: 1.5rem;
      display: flex;
      justify-content: space-between;
      align-items: center;
      flex-wrap: wrap;
      gap: 1.25rem;
      box-shadow: 3px 3px 0 var(--border);
      position: relative;
      overflow: hidden;
    }

    .balance-label {
      font-family: var(--font-mono);
      font-size: 11px;
      font-weight: 800;
      color: var(--text-muted);
      letter-spacing: 0.05em;
    }

    .balance-val {
      font-size: 2.2rem;
      font-weight: 800;
      color: var(--neon-cyan);
      font-family: var(--font-sans);
      margin: 0.3rem 0;
      display: flex;
      align-items: baseline;
      gap: 0.4rem;
    }

    .balance-cur {
      font-size: 1.2rem;
      font-weight: 800;
      color: var(--text);
    }

    .account-meta-row {
      display: flex;
      gap: 1rem;
      font-family: var(--font-mono);
      font-size: 11px;
      color: var(--text-dim);
      flex-wrap: wrap;
    }

    .account-addr {
      color: var(--neon-cyan);
      cursor: pointer;
      font-weight: 700;
      text-decoration: underline;
    }

    .balance-actions {
      display: flex;
      gap: 0.6rem;
      flex-wrap: wrap;
    }

    .btn-action {
      background: var(--neon-cyan);
      color: #FFFFFF;
      border: 1.5px solid var(--border);
      border-radius: 6px;
      padding: 0.65rem 1.25rem;
      font-family: var(--font-mono);
      font-weight: 800;
      font-size: 12px;
      cursor: pointer;
      display: flex;
      align-items: center;
      gap: 0.4rem;
      box-shadow: 2px 2px 0 var(--border);
      transition: all 0.15s ease;
    }

    .btn-action:hover {
      background: #9A6F0B;
    }

    .btn-action-sec {
      background: #FAF8F3;
      border: 1.5px solid var(--border);
      color: var(--text);
      box-shadow: 2px 2px 0 var(--border);
    }

    .btn-action-sec:hover {
      background: #FFFFFF;
      color: var(--neon-cyan);
    }

    /* Tabs Bar */
    .tab-strip {
      display: flex;
      gap: 0.5rem;
      border-bottom: 1.5px solid var(--border);
      padding-bottom: 0.5rem;
      flex-wrap: wrap;
    }

    .tab-btn {
      background: #FFFFFF;
      border: 1.5px solid var(--border);
      color: var(--text-muted);
      font-family: var(--font-mono);
      font-size: 11.5px;
      font-weight: 700;
      padding: 0.45rem 1rem;
      border-radius: 6px;
      cursor: pointer;
      box-shadow: 1.5px 1.5px 0 var(--border);
      transition: all 0.15s ease;
    }

    .tab-btn:hover {
      color: var(--text);
      background: #FAF8F3;
    }

    .tab-btn.active {
      background: var(--neon-cyan);
      border-color: var(--border);
      color: #FFFFFF;
      font-weight: 800;
    }

    /* Bento Grid for Transfer & Faucet */
    .bento-grid {
      display: grid;
      grid-template-columns: 1fr 1fr;
      gap: 1.25rem;
    }

    @media (max-width: 768px) {
      body {
        padding: 0.5rem;
      }
      .wallet-header {
        flex-direction: column;
        align-items: flex-start;
        gap: 0.5rem;
      }
      .header-actions {
        width: 100%;
        justify-content: space-between;
      }
      .bento-grid {
        grid-template-columns: 1fr;
        gap: 0.75rem;
      }
      .card {
        padding: 0.85rem !important;
      }
      .balance-amount {
        font-size: 1.85rem !important;
      }
      .tx-table {
        display: block;
        overflow-x: auto;
        white-space: nowrap;
      }
    }

    .card {
      background: var(--surface);
      border: 1.5px solid var(--border);
      border-radius: 8px;
      padding: 1.25rem;
      display: flex;
      flex-direction: column;
      gap: 1rem;
      box-shadow: 2px 2px 0 var(--border);
    }

    .card-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      font-family: var(--font-mono);
      font-size: 12px;
      font-weight: 800;
      color: var(--text);
      border-bottom: 1.5px solid var(--border);
      padding-bottom: 0.5rem;
    }

    .form-group {
      display: flex;
      flex-direction: column;
      gap: 0.35rem;
    }

    .form-label {
      font-family: var(--font-mono);
      font-size: 11px;
      font-weight: 700;
      color: var(--text-muted);
    }

    .form-input {
      background: #FAF8F3;
      border: 1.5px solid var(--border);
      border-radius: 6px;
      padding: 0.65rem 0.85rem;
      color: var(--text);
      font-family: var(--font-mono);
      font-size: 12px;
      outline: none;
      box-shadow: inset 1px 1px 2px rgba(30,27,24,0.04);
    }

    .form-input:focus {
      border-color: var(--border-focus);
    }

    /* DAG Graph Canvas Area */
    .dag-viz-card {
      background: var(--surface);
      border: 1.5px solid var(--border);
      border-radius: 8px;
      padding: 1.25rem;
      display: flex;
      flex-direction: column;
      gap: 0.75rem;
      box-shadow: 2px 2px 0 var(--border);
    }

    .dag-canvas-container {
      width: 100%;
      height: 180px;
      background: #FAF8F3;
      border: 1.5px solid var(--border);
      border-radius: 8px;
      position: relative;
      overflow: hidden;
      box-shadow: inset 1px 1px 3px rgba(30,27,24,0.05);
    }

    /* Transactions Table */
    .tx-table {
      width: 100%;
      border-collapse: collapse;
      font-family: var(--font-mono);
      font-size: 11px;
      border: 1.5px solid var(--border);
      border-radius: 6px;
      overflow: hidden;
    }

    .tx-table th {
      text-align: left;
      padding: 0.5rem 0.6rem;
      color: var(--text-muted);
      background: #FAF8F3;
      border-bottom: 1.5px solid var(--border);
      font-weight: 800;
    }

    .tx-table td {
      padding: 0.6rem;
      border-bottom: 1px solid #EFECE4;
      color: var(--text);
    }

    .tx-badge {
      display: inline-block;
      padding: 2px 6px;
      border-radius: 4px;
      font-size: 9.5px;
      font-weight: 800;
    }

    .tx-badge-send {
      background: rgba(192, 57, 43, 0.1);
      border: 1px solid var(--neon-crimson);
      color: var(--neon-crimson);
    }

    .tx-badge-recv {
      background: rgba(184, 134, 11, 0.1);
      border: 1px solid var(--neon-cyan);
      color: var(--neon-cyan);
    }

    .tx-badge-faucet {
      background: rgba(184, 134, 11, 0.1);
      border: 1px solid var(--neon-cyan);
      color: var(--neon-cyan);
    }
  </style>
</head>
<body>

  <div class="container">

    <!-- Top App Navigation Bar -->
    <header class="wallet-header">
      <div class="brand-title">
        <span style="font-size:22px; color:var(--neon-cyan);">◈</span>
        <h1>VAELOR WALLET & DAG</h1>
        <span class="badge-vaelor">FEELESS L1 · $0.00 GAS</span>
      </div>

      <div class="nav-actions">
        <span id="auth-status-tag" class="btn-pill" style="border-color:var(--neon-cyan); color:var(--neon-cyan);">
          ● zoth:authenticating...
        </span>
        <button class="btn-pill" onclick="claimFaucet()" title="Claim testnet VLR tokens">💧 Faucet (+50 ◈)</button>
        <button class="btn-pill" onclick="resetWalletState()" style="color:var(--neon-crimson);">Reset</button>
        <a href="https://buy.stripe.com/3cIfZg27PdKo2D64Ocfw40X" target="_blank" class="btn-pill">☕ Coffee</a>
      </div>
    </header>

    <!-- Balance Hero Banner -->
    <div class="balance-card">
      <div>
        <div class="balance-label">ACCOUNT LATTICE TOTAL BALANCE</div>
        <div class="balance-val">
          <span id="balance-num">250.00</span>
          <span class="balance-cur">◈ VLR</span>
        </div>
        <div class="account-meta-row">
          <div>Address: <span id="account-address" class="account-addr" onclick="copyAddress()">vlr_loading...</span></div>
          <div>Nonce: <strong id="account-nonce" style="color:var(--text);">0</strong></div>
          <div>Gas: <strong style="color:var(--neon-emerald);">$0.00 FOREVER</strong></div>
          <div>Finality: <strong style="color:var(--neon-cyan);">&lt; 20ms DAG</strong></div>
        </div>
      </div>

      <div class="balance-actions">
        <button class="btn-action" onclick="switchTab('transfer')">➔ Send VLR</button>
        <button class="btn-action btn-action-sec" onclick="switchTab('receive')">⤓ Receive / Invoice</button>
      </div>
    </div>

    <!-- Navigation Tab Strip -->
    <div class="tab-strip">
      <button class="tab-btn active" id="tab-btn-dag" onclick="switchTab('dag')">🕸️ Account Lattice DAG</button>
      <button class="tab-btn" id="tab-btn-transfer" onclick="switchTab('transfer')">➔ Feeless Transfer</button>
      <button class="tab-btn" id="tab-btn-receive" onclick="switchTab('receive')">⤓ Receive / Pay Request</button>
      <button class="tab-btn" id="tab-btn-history" onclick="switchTab('history')">📜 Block History</button>
    </div>

    <!-- Tab 1: Interactive Account Lattice DAG Visualizer -->
    <div id="view-dag" class="dag-viz-card">
      <div class="card-header">
        <span>ACCOUNT LATTICE DIRECTED ACYCLIC GRAPH (DAG)</span>
        <span style="font-size:10px; color:var(--neon-emerald);">● LIVE RECIPIENT FRONTIER BLOCKS</span>
      </div>
      <div style="font-size:11px; color:var(--text-muted); font-family:var(--font-mono);">
        In Vaelor L1, each account owns its own asynchronous blockchain (account lattice). Transactions link send and receive blocks without waiting for global block mining wars.
      </div>
      <div class="dag-canvas-container" id="dag-container">
        <svg id="dag-svg" width="100%" height="100%" style="overflow:visible;"></svg>
      </div>
      <div id="dag-block-inspector" style="background:#FFFFFF; border:1.5px solid var(--border); border-radius:6px; padding:0.6rem 0.85rem; font-family:var(--font-mono); font-size:10.5px; display:none; box-shadow:1.5px 1.5px 0 var(--border);">
        <span style="color:var(--neon-cyan); font-weight:800;">BLOCK INSPECTOR: </span><span id="inspect-content" style="color:var(--text-muted);">Click any node in the DAG above to view cryptographic block proof.</span>
      </div>
    </div>

    <!-- Tab 2: Feeless Transfer -->
    <div id="view-transfer" class="card" style="display:none;">
      <div class="card-header">
        <span>INITIATE FEELESS VAELOR L1 TRANSACTION</span>
        <span style="color:var(--neon-emerald); font-weight:800;">$0.00 INTERCHANGE CUT</span>
      </div>
      <div class="form-group">
        <label class="form-label">RECIPIENT ADDRESS (vlr_&lt;hex&gt; or zoth:&lt;hex&gt;)</label>
        <input type="text" id="send-dest-input" class="form-input" placeholder="vlr_8e4a91b... or zoth:peer-alias">
      </div>
      <div class="form-group">
        <label class="form-label">AMOUNT IN VAELOR (◈ VLR)</label>
        <input type="number" id="send-amount-input" class="form-input" placeholder="10.00" min="0.01" step="0.01">
      </div>
      <div class="form-group">
        <label class="form-label">CRYPTOGRAPHIC MEMO / ITEM INVOICE (Optional)</label>
        <input type="text" id="send-memo-input" class="form-input" placeholder="Invoice #1042 for encrypted bandwidth...">
      </div>
      <div style="display:flex; justify-content:space-between; align-items:center; margin-top:0.5rem; flex-wrap:wrap; gap:0.5rem;">
        <div style="font-family:var(--font-mono); font-size:11px; color:var(--text-dim);">
          Est. Network Fee: <strong style="color:var(--neon-emerald);">$0.00 FOREVER</strong> • Finality: <strong style="color:var(--neon-cyan);">&lt; 20ms DAG</strong>
        </div>
        <button class="btn-action" onclick="executeTransfer()">Confirm & Sign DAG Block ➔</button>
      </div>
    </div>

    <!-- Tab 3: Receive / Invoice -->
    <div id="view-receive" class="card" style="display:none;">
      <div class="card-header">
        <span>RECEIVE VAELOR PAYMENTS & GENERATE INVOICES</span>
        <span style="color:var(--neon-cyan); font-weight:800;">PEER-TO-PEER SETTLEMENT</span>
      </div>
      <div style="display:flex; gap:1.5rem; align-items:center; flex-wrap:wrap;">
        <div style="background:#FAF8F3; padding:0.75rem; border-radius:8px; border:1.5px solid var(--border); box-shadow:1.5px 1.5px 0 var(--border); display:flex; align-items:center; justify-content:center;">
          <div id="qr-placeholder" style="width:120px; height:120px; background:#FFFFFF; border:1.5px solid var(--border); border-radius:6px; display:flex; align-items:center; justify-content:center; color:#111111; font-family:var(--font-mono); font-size:10px; font-weight:700; text-align:center; padding:0.5rem;">
            [VAELOR QR CODE]<br><span style="color:var(--neon-cyan);">vlr_addr</span>
          </div>
        </div>
        <div style="flex:1; display:flex; flex-direction:column; gap:0.6rem;">
          <div class="form-group">
            <label class="form-label">YOUR IMMUTABLE VLR ADDRESS</label>
            <input type="text" id="receive-address-input" class="form-input" readonly>
          </div>
          <div class="form-group">
            <label class="form-label">REQUEST SPECIFIC AMOUNT (Optional ◈ VLR)</label>
            <input type="number" id="receive-amount-input" class="form-input" placeholder="25.00" oninput="updatePaymentURI()">
          </div>
          <div class="form-group">
            <label class="form-label">SHAREABLE PAYMENT URI</label>
            <input type="text" id="receive-uri-input" class="form-input" readonly onclick="this.select()">
          </div>
        </div>
      </div>
    </div>

    <!-- Tab 4: Block History -->
    <div id="view-history" class="card" style="display:none;">
      <div class="card-header">
        <span>CRYPTOGRAPHIC SETTLEMENT LEDGER</span>
        <span id="history-count" style="color:var(--text-muted);">0 BLOCKS</span>
      </div>
      <div style="overflow-x:auto;">
        <table class="tx-table">
          <thead>
            <tr>
              <th>TYPE</th>
              <th>BLOCK HASH</th>
              <th>PEER / RECIPIENT</th>
              <th>AMOUNT</th>
              <th>FEE</th>
              <th>TIMESTAMP</th>
            </tr>
          </thead>
          <tbody id="tx-tbody">
            <!-- Dynamically populated -->
          </tbody>
        </table>
      </div>
    </div>

  </div>

  <script>
    // State
    let myNodeID = 'zoth:local';
    let myAlias = 'Anonymous';
    let vlrAddress = 'vlr_init';
    let balance = parseFloat(localStorage.getItem('vlr_balance') || '250.00');
    let nonce = parseInt(localStorage.getItem('vlr_nonce') || '1', 10);
    let blocks = JSON.parse(localStorage.getItem('vlr_blocks') || '[]');

    async function init() {
      // 1. Attempt to sync with native Go Vaelor L1 DAG daemon
      try {
        const res = await fetch('/api/ledger/account');
        if (res.ok) {
          const acc = await res.json();
          if (acc.account) vlrAddress = acc.account;
          if (typeof acc.balance === 'number') balance = acc.balance;
          if (acc.nonce) nonce = acc.nonce;
        }
        const histRes = await fetch('/api/ledger/history');
        if (histRes.ok) {
          const hist = await histRes.json();
          if (hist.blocks && hist.blocks.length > 0) {
            blocks = hist.blocks;
            saveState();
          }
        }
      } catch (_) {}

      if (blocks.length === 0) {
        // Initialize with Genesis Faucet Block
        const genHash = 'vlr_gen_' + Math.random().toString(16).substring(2, 10);
        blocks.push({
          type: 'faucet',
          hash: genHash,
          prev: '0000000000000000',
          peer: 'Vaelor Genesis Node',
          amount: 250.00,
          balance: 250.00,
          memo: 'Genesis Account Lattice Initialization',
          timestamp: new Date().toISOString()
        });
        saveState();
      }

      updateDisplay();
      renderDAG();
      renderHistory();

      // Request ambient authentication from parent shell
      window.parent.postMessage({ type: 'ZOTH_REQUEST_AUTH', appSlug: 'zoth-wallet' }, '*');
    }

    function updateDisplay() {
      document.getElementById('balance-num').textContent = balance.toFixed(2);
      document.getElementById('account-nonce').textContent = nonce;
      document.getElementById('account-address').textContent = vlrAddress.substring(0, 16) + '...';
      document.getElementById('receive-address-input').value = vlrAddress;
      updatePaymentURI();
    }

    function switchTab(tab) {
      ['dag', 'transfer', 'receive', 'history'].forEach(t => {
        const view = document.getElementById('view-' + t);
        const btn = document.getElementById('tab-btn-' + t);
        if (view) view.style.display = (t === tab) ? 'flex' : 'none';
        if (btn) {
          if (t === tab) btn.classList.add('active');
          else btn.classList.remove('active');
        }
      });
      if (tab === 'dag') renderDAG();
    }

    async function executeTransfer() {
      const dest = document.getElementById('send-dest-input').value.trim();
      const amt = parseFloat(document.getElementById('send-amount-input').value);
      const memo = document.getElementById('send-memo-input').value.trim();

      if (!dest) {
        alert('Please enter a recipient address');
        return;
      }
      if (isNaN(amt) || amt <= 0) {
        alert('Please enter a valid amount');
        return;
      }
      if (amt > balance) {
        alert('Insufficient balance. Claim the faucet for testnet VLR.');
        return;
      }

      let remoteSuccess = false;
      let txHash = '';

      // 1. Attempt transfer via native Go Vaelor L1 DAG daemon
      try {
        const res = await fetch('/api/ledger/send', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ recipient: dest, amount: amt, memo: memo || 'Feeless Transfer' })
        });
        if (res.ok) {
          const data = await res.json();
          if (data.block) {
            blocks.push(data.block);
            balance = data.balance;
            nonce = data.block.nonce;
            txHash = data.block.hash;
            remoteSuccess = true;
          }
        }
      } catch (_) {}

      // 2. Fallback to client-side lattice simulation if running offline/sandboxed
      if (!remoteSuccess) {
        balance -= amt;
        nonce++;
        const prevHash = blocks.length > 0 ? blocks[blocks.length - 1].hash : '00000000';
        txHash = 'vlr_send_' + Math.random().toString(16).substring(2, 14);

        const block = {
          type: 'send',
          hash: txHash,
          prev: prevHash,
          peer: dest,
          amount: amt,
          balance: balance,
          memo: memo || 'Feeless Transfer',
          timestamp: new Date().toISOString()
        };
        blocks.push(block);
      }

      saveState();

      // Post notification to parent mesh
      window.parent.postMessage({
        type: 'ZOTH_BROADCAST',
        message: '[VAELOR L1] ' + myAlias + ' sent ' + amt.toFixed(2) + ' VLR to ' + dest.substring(0, 12) + '.. ($0.00 gas)'
      }, '*');

      updateDisplay();
      renderDAG();
      renderHistory();
      switchTab('dag');
      alert('Transaction Confirmed!\nHash: ' + txHash + '\nDAG Finality: 18ms\nGas Fee: $0.00');

      document.getElementById('send-dest-input').value = '';
      document.getElementById('send-amount-input').value = '';
      document.getElementById('send-memo-input').value = '';
    }

    async function claimFaucet() {
      const amt = 50.00;
      let remoteSuccess = false;

      // 1. Attempt faucet via native Go Vaelor L1 DAG daemon
      try {
        const res = await fetch('/api/ledger/faucet', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ amount: amt })
        });
        if (res.ok) {
          const data = await res.json();
          if (data.block) {
            blocks.push(data.block);
            balance = data.balance;
            nonce = data.block.nonce;
            remoteSuccess = true;
          }
        }
      } catch (_) {}

      // 2. Fallback to local simulation
      if (!remoteSuccess) {
        balance += amt;
        nonce++;
        const prevHash = blocks.length > 0 ? blocks[blocks.length - 1].hash : '00000000';
        const txHash = 'vlr_faucet_' + Math.random().toString(16).substring(2, 12);

        const block = {
          type: 'faucet',
          hash: txHash,
          prev: prevHash,
          peer: 'Testnet Feeless Faucet',
          amount: amt,
          balance: balance,
          memo: 'Faucet Claim',
          timestamp: new Date().toISOString()
        };
        blocks.push(block);
      }

      saveState();
      updateDisplay();
      renderDAG();
      renderHistory();
      alert('Claimed +50.00 ◈ VLR from Testnet Faucet!');
    }

    function renderDAG() {
      const svg = document.getElementById('dag-svg');
      if (!svg) return;
      svg.innerHTML = '';

      const w = svg.clientWidth || 800;
      const h = svg.clientHeight || 180;
      const displayBlocks = blocks.slice(-8); // Show latest 8 blocks
      const stepX = Math.max(80, (w - 80) / Math.max(1, displayBlocks.length - 1));
      const posY = h / 2;

      // Draw connecting DAG lattice lines
      for (let i = 0; i < displayBlocks.length - 1; i++) {
        const x1 = 40 + i * stepX;
        const x2 = 40 + (i + 1) * stepX;
        const line = document.createElementNS('http://www.w3.org/2000/svg', 'line');
        line.setAttribute('x1', x1);
        line.setAttribute('y1', posY);
        line.setAttribute('x2', x2);
        line.setAttribute('y2', posY);
        line.setAttribute('stroke', '#B8860B');
        line.setAttribute('stroke-width', '2');
        line.setAttribute('stroke-dasharray', '4 4');
        svg.appendChild(line);
      }

      // Draw DAG Node blocks
      displayBlocks.forEach((b, idx) => {
        const x = 40 + idx * stepX;
        const color = b.type === 'send' ? '#C0392B' : '#B8860B';

        const g = document.createElementNS('http://www.w3.org/2000/svg', 'g');
        g.style.cursor = 'pointer';
        g.onclick = () => inspectBlock(b);

        // Tactile white circle with border
        const circle = document.createElementNS('http://www.w3.org/2000/svg', 'circle');
        circle.setAttribute('cx', x);
        circle.setAttribute('cy', posY);
        circle.setAttribute('r', '14');
        circle.setAttribute('fill', '#FFFFFF');
        circle.setAttribute('stroke', color);
        circle.setAttribute('stroke-width', '2.5');
        g.appendChild(circle);

        // Label
        const txt = document.createElementNS('http://www.w3.org/2000/svg', 'text');
        txt.setAttribute('x', x);
        txt.setAttribute('y', posY + 28);
        txt.setAttribute('fill', '#111111');
        txt.setAttribute('font-family', 'JetBrains Mono');
        txt.setAttribute('font-size', '9.5');
        txt.setAttribute('font-weight', '700');
        txt.setAttribute('text-anchor', 'middle');
        txt.textContent = b.type.toUpperCase();
        g.appendChild(txt);

        // Block index
        const subTxt = document.createElementNS('http://www.w3.org/2000/svg', 'text');
        subTxt.setAttribute('x', x);
        subTxt.setAttribute('y', posY + 4);
        subTxt.setAttribute('fill', color);
        subTxt.setAttribute('font-family', 'JetBrains Mono');
        subTxt.setAttribute('font-size', '10');
        subTxt.setAttribute('font-weight', '800');
        subTxt.setAttribute('text-anchor', 'middle');
        subTxt.textContent = idx + 1;
        g.appendChild(subTxt);

        svg.appendChild(g);
      });
    }

    function inspectBlock(b) {
      const box = document.getElementById('dag-block-inspector');
      const content = document.getElementById('inspect-content');
      box.style.display = 'block';
      content.innerHTML = '<br>' +
        'Hash: <code style="color:#B8860B; font-weight:800;">' + b.hash + '</code><br>' +
        'Type: <strong style="color:#111111;">' + b.type.toUpperCase() + '</strong> • Prev Hash: <code style="color:#555047;">' + b.prev + '</code><br>' +
        'Amount: <strong style="color:#B8860B;">' + b.amount.toFixed(2) + ' ◈ VLR</strong> • Balance After: <strong style="color:#111111;">' + b.balance.toFixed(2) + ' ◈ VLR</strong><br>' +
        'Peer: <span style="color:#111111; font-weight:600;">' + escapeHtml(b.peer) + '</span> • Memo: ' + escapeHtml(b.memo) + '<br>' +
        'Timestamp: ' + b.timestamp + ' • Gas: <strong style="color:#B8860B;">$0.00</strong>';
    }

    function renderHistory() {
      const tbody = document.getElementById('tx-tbody');
      tbody.innerHTML = '';
      document.getElementById('history-count').textContent = blocks.length + ' BLOCKS';

      blocks.slice().reverse().forEach(b => {
        const tr = document.createElement('tr');
        const badgeClass = b.type === 'send' ? 'tx-badge-send' : (b.type === 'faucet' ? 'tx-badge-faucet' : 'tx-badge-recv');
        const sign = b.type === 'send' ? '-' : '+';
        const color = b.type === 'send' ? 'var(--neon-crimson)' : 'var(--neon-emerald)';

        tr.innerHTML = 
          '<td><span class="tx-badge ' + badgeClass + '">' + b.type.toUpperCase() + '</span></td>' +
          '<td><code>' + b.hash.substring(0, 16) + '...</code></td>' +
          '<td style="color:var(--neon-cyan);">' + escapeHtml(b.peer.substring(0, 20)) + '</td>' +
          '<td style="color:' + color + '; font-weight:800;">' + sign + b.amount.toFixed(2) + ' ◈</td>' +
          '<td style="color:var(--neon-emerald);">$0.00</td>' +
          '<td style="color:var(--text-dim);">' + new Date(b.timestamp).toLocaleTimeString() + '</td>';
        tbody.appendChild(tr);
      });
    }

    function updatePaymentURI() {
      const reqAmt = parseFloat(document.getElementById('receive-amount-input').value) || 0;
      let uri = 'vlr:pay?to=' + encodeURIComponent(vlrAddress);
      if (reqAmt > 0) uri += '&amount=' + reqAmt.toFixed(2);
      document.getElementById('receive-uri-input').value = uri;
    }

    function copyAddress() {
      navigator.clipboard.writeText(vlrAddress);
      alert('Copied Vaelor Address: ' + vlrAddress);
    }

    function resetWalletState() {
      if (confirm('Reset wallet to Genesis state? All local DAG blocks will be wiped.')) {
        localStorage.removeItem('vlr_balance');
        localStorage.removeItem('vlr_nonce');
        localStorage.removeItem('vlr_blocks');
        balance = 250.00;
        nonce = 1;
        blocks = [];
        init();
      }
    }

    function saveState() {
      localStorage.setItem('vlr_balance', balance.toString());
      localStorage.setItem('vlr_nonce', nonce.toString());
      localStorage.setItem('vlr_blocks', JSON.stringify(blocks));
    }

    function escapeHtml(str) {
      if (!str) return '';
      return String(str).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
    }

    // Parent Event Bus
    window.addEventListener('message', (e) => {
      if (!e.data || !e.data.type) return;

      if (e.data.type === 'ZOTH_AUTH_SUCCESS') {
        const auth = e.data.auth;
        if (auth) {
          myNodeID = auth.node_id || myNodeID;
          myAlias = auth.alias || myAlias;
          vlrAddress = 'vlr_' + myNodeID.replace('zoth:', '');
          document.getElementById('auth-status-tag').textContent = '● ' + myAlias + ' (' + vlrAddress.substring(0, 12) + '..)';
          updateDisplay();
        }
      }
    });

    window.addEventListener('DOMContentLoaded', init);
  </script>
</body>
</html>
`
