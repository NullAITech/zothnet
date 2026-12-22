package apps

// Built-in Starter App 6: ZothRadio Darknet Synth
const starterAppZothRadio = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>ZothRadio • Cybernetic Darknet Generative Synthesizer</title>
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
      --neon-magenta: #9A6F0B;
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
      font-size: 1.6rem;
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

    .status-badge {
      background: rgba(184, 134, 11, 0.1);
      border: 2px solid var(--border);
      border-radius: 6px;
      padding: 0.4rem 0.8rem;
      font-size: 11px;
      font-weight: 700;
      color: var(--neon-cyan);
      display: inline-flex;
      align-items: center;
      gap: 0.5rem;
      box-shadow: 2px 2px 0px var(--border);
    }
    .status-badge.live {
      background: rgba(30, 123, 73, 0.1);
      border-color: var(--border);
      color: var(--neon-emerald);
    }

    .pulse-dot {
      width: 7px;
      height: 7px;
      border-radius: 50%;
      background: currentColor;
      box-shadow: 0 0 8px currentColor;
      animation: pulse 1.8s infinite;
    }

    @keyframes pulse {
      0%, 100% { opacity: 1; transform: scale(1); }
      50% { opacity: 0.3; transform: scale(0.8); }
    }

    /* Visualizer Canvas Area */
    .visualizer-card {
      background: #FFFFFF;
      border: 2px solid var(--border);
      border-radius: 10px;
      padding: 0.85rem;
      margin-bottom: 1.25rem;
      position: relative;
      overflow: hidden;
      box-shadow: 3px 3px 0px var(--border);
    }

    .viz-toolbar {
      display: flex;
      justify-content: space-between;
      align-items: center;
      margin-bottom: 0.6rem;
      flex-wrap: wrap;
      gap: 0.5rem;
    }

    .viz-mode-group {
      display: flex;
      gap: 0.35rem;
    }

    canvas {
      width: 100%;
      height: 220px;
      background: #FAF8F3;
      border: 2px solid var(--border);
      border-radius: 6px;
      display: block;
    }

    .viz-telemetry {
      display: flex;
      justify-content: space-between;
      align-items: center;
      margin-top: 0.5rem;
      font-size: 10.5px;
      color: var(--text-dim);
    }

    /* Master Power Switch Bar */
    .power-bar {
      background: var(--card-bg);
      border: 2px solid var(--border);
      border-radius: 8px;
      padding: 1rem 1.25rem;
      margin-bottom: 1.25rem;
      display: flex;
      justify-content: space-between;
      align-items: center;
      flex-wrap: wrap;
      gap: 0.75rem;
      box-shadow: 3px 3px 0px var(--border);
    }

    /* Preset Matrix */
    .presets-card {
      background: var(--card-bg);
      border: 1px solid var(--border);
      border-radius: 8px;
      padding: 1rem;
      margin-bottom: 1.25rem;
    }

    .preset-grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(210px, 1fr));
      gap: 0.65rem;
      margin-top: 0.75rem;
    }

    .preset-btn {
      background: #0A101D;
      border: 1px solid var(--border);
      border-radius: 6px;
      padding: 0.75rem 0.85rem;
      text-align: left;
      cursor: pointer;
      transition: all 0.15s ease;
      display: flex;
      flex-direction: column;
      gap: 0.25rem;
    }
    .preset-btn:hover {
      border-color: var(--neon-cyan);
      background: #0E1626;
    }
    .preset-btn.active {
      border-color: var(--neon-emerald);
      background: rgba(0, 255, 163, 0.08);
      box-shadow: 0 0 14px rgba(0, 255, 163, 0.15);
    }

    .preset-title {
      font-size: 12px;
      font-weight: 700;
      color: var(--text-main);
      display: flex;
      justify-content: space-between;
      align-items: center;
    }
    .preset-btn.active .preset-title {
      color: var(--neon-emerald);
    }

    .preset-desc {
      font-size: 10.5px;
      color: var(--text-muted);
      line-height: 1.35;
    }

    /* Hardware Control Sliders */
    .controls-grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
      gap: 1rem;
      background: var(--card-bg);
      border: 1px solid var(--border);
      border-radius: 8px;
      padding: 1.25rem;
      margin-bottom: 1.25rem;
    }

    .control-item {
      display: flex;
      flex-direction: column;
      gap: 0.45rem;
    }

    .control-label-row {
      display: flex;
      justify-content: space-between;
      align-items: center;
      font-size: 11px;
      font-weight: 700;
      color: var(--text-muted);
    }

    .control-val {
      color: var(--neon-cyan);
      font-family: var(--font-mono);
    }

    input[type=range] {
      -webkit-appearance: none;
      width: 100%;
      height: 5px;
      background: #141E33;
      border-radius: 3px;
      outline: none;
    }
    input[type=range]::-webkit-slider-thumb {
      -webkit-appearance: none;
      width: 14px;
      height: 14px;
      background: var(--neon-emerald);
      border-radius: 50%;
      cursor: pointer;
      box-shadow: 0 0 8px var(--neon-emerald);
      transition: transform 0.1s ease;
    }
    input[type=range]::-webkit-slider-thumb:hover {
      transform: scale(1.3);
    }

    /* Live Cybernetic Note Pads */
    .pads-card {
      background: var(--card-bg);
      border: 1px solid var(--border);
      border-radius: 8px;
      padding: 1rem;
      margin-bottom: 1.5rem;
    }

    .pads-grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(65px, 1fr));
      gap: 0.5rem;
      margin-top: 0.75rem;
    }

    .pad-btn {
      background: #080D1A;
      border: 1px solid var(--border-bright);
      border-radius: 6px;
      padding: 0.85rem 0.4rem;
      text-align: center;
      cursor: pointer;
      transition: all 0.1s ease;
      user-select: none;
    }
    .pad-btn:hover {
      border-color: var(--neon-cyan);
      background: #0F172A;
    }
    .pad-btn:active, .pad-btn.pressed {
      background: var(--neon-cyan);
      color: #000;
      border-color: var(--neon-cyan);
      box-shadow: 0 0 14px var(--neon-cyan);
      transform: translateY(2px);
    }

    .pad-note {
      font-size: 14px;
      font-weight: 800;
      font-family: var(--font-sans);
    }

    .pad-freq {
      font-size: 9.5px;
      color: var(--text-dim);
      margin-top: 0.2rem;
    }
    .pad-btn:active .pad-freq, .pad-btn.pressed .pad-freq {
      color: #000;
    }

    /* Standard Button Archetype */
    button {
      background: #141C2E;
      color: var(--text-main);
      border: 1px solid var(--border-bright);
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

    button.amber {
      background: var(--neon-amber);
      color: #000;
      border-color: var(--neon-amber);
    }
    button.amber:hover {
      background: #E5A600;
      box-shadow: 0 0 14px rgba(255, 184, 0, 0.6);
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

    button.active-mode {
      background: rgba(0, 229, 255, 0.15);
      border-color: var(--neon-cyan);
      color: var(--neon-cyan);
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
        <span class="brand-icon">📻</span>
        <div>
          <h1>ZOTHRADIO // CYBERNETIC DARKNET SYNTH</h1>
          <div class="subtitle">Pure Procedural WebAudio • 0 External Audio Files • 60 FPS Real-Time Oscilloscope</div>
        </div>
      </div>
      <div class="status-badge" id="radio-status-pill">
        <span class="pulse-dot"></span>
        <span id="radio-status-text">RECEIVER STANDBY</span>
      </div>
    </header>

    <!-- Master Power & Transceiver Bar -->
    <div class="power-bar">
      <div>
        <div style="font-size:11px; color:var(--text-dim); font-weight:700;">STATION TUNING:</div>
        <div style="font-size:16px; font-weight:800; color:var(--neon-emerald); font-family:var(--font-mono);" id="current-preset-label">
          01 · VOID DRONE (432.00 Hz)
        </div>
      </div>
      <div style="display:flex; gap:0.5rem; flex-wrap:wrap;">
        <button class="amber" id="power-toggle-btn" onclick="toggleEngine()">⚡ ENGAGE SYNTH ENGINE</button>
        <button class="secondary" id="drone-mode-btn" onclick="toggleAmbientDrone()">◈ DRONE: ACTIVE</button>
        <button class="secondary" onclick="broadcastRadioFreq()">📡 Broadcast to Mesh</button>
      </div>
    </div>

    <!-- 60 FPS Canvas Visualizer -->
    <div class="visualizer-card">
      <div class="viz-toolbar">
        <div style="display:flex; align-items:center; gap:0.5rem;">
          <strong style="color:var(--neon-emerald); font-size:11.5px;">◈ REAL-TIME WEBAUDIO ANALYSER</strong>
          <span style="font-size:10.5px; color:var(--text-dim);">FFT-1024</span>
        </div>
        <div class="viz-mode-group">
          <button class="secondary active-mode" id="btn-mode-fft" onclick="setVizMode('fft')">Spectrum FFT</button>
          <button class="secondary" id="btn-mode-wave" onclick="setVizMode('wave')">Oscilloscope</button>
        </div>
      </div>

      <canvas id="viz-canvas"></canvas>

      <div class="viz-telemetry">
        <span>SUB · BASS · MID · PRESENCE · AIR</span>
        <span id="viz-telemetry-fps">60 FPS · 0.0 dB</span>
      </div>
    </div>

    <!-- Sound Presets -->
    <div class="presets-card">
      <div style="display:flex; justify-content:space-between; align-items:center;">
        <strong style="font-size:12px; color:var(--text-main); font-family:var(--font-sans);">
          ◈ DARKNET SOUND PRESETS
        </strong>
        <span style="font-size:10.5px; color:var(--text-dim);">7 PROCEDURAL ALGORITHMIC SCAPES</span>
      </div>

      <div class="preset-grid">
        <div class="preset-btn active" onclick="loadPreset(0)" id="preset-0">
          <div class="preset-title"><span>01 · Void Drone</span><span style="color:var(--neon-emerald);">432 Hz</span></div>
          <div class="preset-desc">Sub-bass binaural sine beat, cavern delay, and subtle cosmic pink hiss.</div>
        </div>
        <div class="preset-btn" onclick="loadPreset(1)" id="preset-1">
          <div class="preset-title"><span>02 · Sphinx Mixnet</span><span style="color:var(--neon-cyan);">220 Hz</span></div>
          <div class="preset-desc">1,280B packet relay cadence, rhythmic pulse drone, stereo phased bandpass.</div>
        </div>
        <div class="preset-btn" onclick="loadPreset(2)" id="preset-2">
          <div class="preset-title"><span>03 · Neural Pulse</span><span style="color:var(--neon-amber);">330 Hz</span></div>
          <div class="preset-desc">Generative minor pentatonic arpeggio cycling with tape echo repeats.</div>
        </div>
        <div class="preset-btn" onclick="loadPreset(3)" id="preset-3">
          <div class="preset-title"><span>04 · Darknet Beacon</span><span style="color:var(--neon-magenta);">880 Hz</span></div>
          <div class="preset-desc">Radar blip sweep, rhythmic carrier ping envelope, deep 55Hz sub rumble.</div>
        </div>
        <div class="preset-btn" onclick="loadPreset(4)" id="preset-4">
          <div class="preset-title"><span>05 · Cybernetic Rain</span><span style="color:var(--neon-cyan);">130 Hz</span></div>
          <div class="preset-desc">Procedural brownian noise shaped into rain, warm lowpass sawtooth drone.</div>
        </div>
        <div class="preset-btn" onclick="loadPreset(5)" id="preset-5">
          <div class="preset-title"><span>06 · Vaelor Sub-Bass</span><span style="color:var(--neon-emerald);">55 Hz</span></div>
          <div class="preset-desc">Monolithic 55Hz sub-bass oscillator, saturated harmonics, zero gas vibration.</div>
        </div>
        <div class="preset-btn" onclick="loadPreset(6)" id="preset-6">
          <div class="preset-title"><span>07 · Solaris Horizon</span><span style="color:var(--neon-amber);">164 Hz</span></div>
          <div class="preset-desc">Warm analog poly-saw chord sweep, resonant LFO filter, space chorus.</div>
        </div>
      </div>
    </div>

    <!-- Hardware Synthesizer Controls -->
    <div class="controls-grid">
      <div class="control-item">
        <div class="control-label-row">
          <span>MASTER VOLUME</span>
          <span class="control-val" id="val-vol">75%</span>
        </div>
        <input type="range" id="param-vol" min="0" max="100" value="75" oninput="updateParam('vol', this.value)">
      </div>

      <div class="control-item">
        <div class="control-label-row">
          <span>BASE TUNING (HZ)</span>
          <span class="control-val" id="val-freq">432 Hz</span>
        </div>
        <input type="range" id="param-freq" min="40" max="880" value="432" oninput="updateParam('freq', this.value)">
      </div>

      <div class="control-item">
        <div class="control-label-row">
          <span>FILTER CUTOFF</span>
          <span class="control-val" id="val-cutoff">850 Hz</span>
        </div>
        <input type="range" id="param-cutoff" min="80" max="12000" value="850" oninput="updateParam('cutoff', this.value)">
      </div>

      <div class="control-item">
        <div class="control-label-row">
          <span>FILTER RESONANCE (Q)</span>
          <span class="control-val" id="val-res">4.5</span>
        </div>
        <input type="range" id="param-res" min="0.5" max="20" step="0.5" value="4.5" oninput="updateParam('res', this.value)">
      </div>

      <div class="control-item">
        <div class="control-label-row">
          <span>LFO MODULATION RATE</span>
          <span class="control-val" id="val-lfo">0.12 Hz</span>
        </div>
        <input type="range" id="param-lfo" min="0.05" max="8" step="0.05" value="0.12" oninput="updateParam('lfo', this.value)">
      </div>

      <div class="control-item">
        <div class="control-label-row">
          <span>SPACE DELAY TIME</span>
          <span class="control-val" id="val-delay">380 ms</span>
        </div>
        <input type="range" id="param-delay" min="50" max="900" value="380" oninput="updateParam('delay', this.value)">
      </div>

      <div class="control-item">
        <div class="control-label-row">
          <span>DELAY FEEDBACK</span>
          <span class="control-val" id="val-feedback">55%</span>
        </div>
        <input type="range" id="param-feedback" min="0" max="85" value="55" oninput="updateParam('feedback', this.value)">
      </div>

      <div class="control-item">
        <div class="control-label-row">
          <span>COSMIC NOISE TEXTURE</span>
          <span class="control-val" id="val-noise">30%</span>
        </div>
        <input type="range" id="param-noise" min="0" max="100" value="30" oninput="updateParam('noise', this.value)">
      </div>
    </div>

    <!-- Live Cybernetic Touch Keyboard / Pad -->
    <div class="pads-card">
      <div style="display:flex; justify-content:space-between; align-items:center;">
        <strong style="font-size:12px; color:var(--text-main); font-family:var(--font-sans);">
          ◈ MANUAL CHROMATIC TRIGGER PADS // LIVE LEAD
        </strong>
        <span style="font-size:10.5px; color:var(--text-dim);">CLICK OR PRESS TO PLAY LEAD NOTES</span>
      </div>

      <div class="pads-grid" id="pads-container">
        <!-- Rendered dynamically -->
      </div>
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

  <script>
    // WebAudio Synthesizer Engine
    let audioCtx = null;
    let isRunning = false;
    let isAmbientDrone = true;
    let vizMode = 'fft'; // 'fft' or 'wave'
    let currentPresetIdx = 0;

    // Audio Nodes
    let masterGain = null;
    let compressor = null;
    let carrierOsc = null;
    let subOsc = null;
    let detuneOsc = null;
    let noiseSource = null;
    let noiseGain = null;
    let filter = null;
    let lfoOsc = null;
    let lfoGain = null;
    let delayNode = null;
    let delayFeedback = null;
    let analyser = null;
    let arpeggioTimer = null;

    // Presets Definition
    const PRESETS = [
      {
        name: '01 · VOID DRONE',
        baseFreq: 432,
        type: 'sine',
        subOctave: 1,
        cutoff: 650,
        res: 3.5,
        lfoRate: 0.08,
        delayTime: 0.45,
        delayFb: 0.6,
        noiseLvl: 0.25,
        arpeggiate: false
      },
      {
        name: '02 · SPHINX MIXNET',
        baseFreq: 220,
        type: 'sawtooth',
        subOctave: 1,
        cutoff: 1200,
        res: 6.0,
        lfoRate: 0.5,
        delayTime: 0.28,
        delayFb: 0.5,
        noiseLvl: 0.35,
        arpeggiate: true,
        scale: [220, 247, 261, 293, 329, 392]
      },
      {
        name: '03 · NEURAL PULSE',
        baseFreq: 330,
        type: 'triangle',
        subOctave: 1,
        cutoff: 1800,
        res: 7.5,
        lfoRate: 1.2,
        delayTime: 0.33,
        delayFb: 0.65,
        noiseLvl: 0.15,
        arpeggiate: true,
        scale: [220, 261.6, 293.7, 329.6, 392.0, 440, 523.3]
      },
      {
        name: '04 · DARKNET BEACON',
        baseFreq: 880,
        type: 'sine',
        subOctave: 2,
        cutoff: 2400,
        res: 8.0,
        lfoRate: 0.35,
        delayTime: 0.4,
        delayFb: 0.7,
        noiseLvl: 0.2,
        arpeggiate: false
      },
      {
        name: '05 · CYBERNETIC RAIN',
        baseFreq: 130,
        type: 'sawtooth',
        subOctave: 1,
        cutoff: 480,
        res: 2.5,
        lfoRate: 0.1,
        delayTime: 0.55,
        delayFb: 0.5,
        noiseLvl: 0.75,
        arpeggiate: false
      },
      {
        name: '06 · VAELOR SUB-BASS',
        baseFreq: 55,
        type: 'sine',
        subOctave: 0,
        cutoff: 350,
        res: 4.0,
        lfoRate: 0.05,
        delayTime: 0.2,
        delayFb: 0.3,
        noiseLvl: 0.1,
        arpeggiate: false
      },
      {
        name: '07 · SOLARIS HORIZON',
        baseFreq: 164.8,
        type: 'sawtooth',
        subOctave: 1,
        cutoff: 1400,
        res: 5.5,
        lfoRate: 0.15,
        delayTime: 0.48,
        delayFb: 0.55,
        noiseLvl: 0.25,
        arpeggiate: false
      }
    ];

    // Initialize Audio Graph
    function initAudioGraph() {
      if (audioCtx) return;

      const AudioCtxClass = window.AudioContext || window.webkitAudioContext;
      audioCtx = new AudioCtxClass();

      // Master Compressor Limiter
      compressor = audioCtx.createDynamicsCompressor();
      compressor.threshold.setValueAtTime(-18, audioCtx.currentTime);
      compressor.knee.setValueAtTime(30, audioCtx.currentTime);
      compressor.ratio.setValueAtTime(12, audioCtx.currentTime);
      compressor.attack.setValueAtTime(0.003, audioCtx.currentTime);
      compressor.release.setValueAtTime(0.25, audioCtx.currentTime);

      // Master Gain
      masterGain = audioCtx.createGain();
      masterGain.gain.setValueAtTime(0.75, audioCtx.currentTime);

      // Analyser Node
      analyser = audioCtx.createAnalyser();
      analyser.fftSize = 1024;
      analyser.smoothingTimeConstant = 0.85;

      // Filter Section
      filter = audioCtx.createBiquadFilter();
      filter.type = 'lowpass';
      filter.frequency.setValueAtTime(850, audioCtx.currentTime);
      filter.Q.setValueAtTime(4.5, audioCtx.currentTime);

      // Filter LFO
      lfoOsc = audioCtx.createOscillator();
      lfoOsc.type = 'sine';
      lfoOsc.frequency.setValueAtTime(0.12, audioCtx.currentTime);
      lfoGain = audioCtx.createGain();
      lfoGain.gain.setValueAtTime(300, audioCtx.currentTime);
      lfoOsc.connect(lfoGain);
      lfoGain.connect(filter.frequency);
      lfoOsc.start();

      // Delay Line
      delayNode = audioCtx.createDelay();
      delayNode.delayTime.setValueAtTime(0.38, audioCtx.currentTime);
      delayFeedback = audioCtx.createGain();
      delayFeedback.gain.setValueAtTime(0.55, audioCtx.currentTime);
      delayNode.connect(delayFeedback);
      delayFeedback.connect(delayNode);
      delayNode.connect(filter);

      // Procedural Pink / Brownian Noise Generator
      const bufferSize = audioCtx.sampleRate * 4;
      const noiseBuffer = audioCtx.createBuffer(2, bufferSize, audioCtx.sampleRate);
      for (let channel = 0; channel < 2; channel++) {
        const data = noiseBuffer.getChannelData(channel);
        let b0 = 0, b1 = 0, b2 = 0, b3 = 0, b4 = 0, b5 = 0, b6 = 0;
        for (let i = 0; i < bufferSize; i++) {
          const white = Math.random() * 2 - 1;
          b0 = 0.99886 * b0 + white * 0.0555179;
          b1 = 0.99332 * b1 + white * 0.0750759;
          b2 = 0.96900 * b2 + white * 0.1538520;
          b3 = 0.86650 * b3 + white * 0.3104856;
          b4 = 0.55000 * b4 + white * 0.5329522;
          b5 = -0.7616 * b5 - white * 0.0168980;
          data[i] = (b0 + b1 + b2 + b3 + b4 + b5 + b6 + white * 0.5362) * 0.07;
          b6 = white * 0.115926;
        }
      }
      noiseSource = audioCtx.createBufferSource();
      noiseSource.buffer = noiseBuffer;
      noiseSource.loop = true;
      noiseGain = audioCtx.createGain();
      noiseGain.gain.setValueAtTime(0.3, audioCtx.currentTime);
      noiseSource.connect(noiseGain);
      noiseGain.connect(filter);
      noiseSource.start();

      // Voice Oscillators
      carrierOsc = audioCtx.createOscillator();
      carrierOsc.type = 'sine';
      carrierOsc.frequency.setValueAtTime(432, audioCtx.currentTime);

      subOsc = audioCtx.createOscillator();
      subOsc.type = 'sine';
      subOsc.frequency.setValueAtTime(216, audioCtx.currentTime);

      detuneOsc = audioCtx.createOscillator();
      detuneOsc.type = 'sine';
      detuneOsc.frequency.setValueAtTime(434.5, audioCtx.currentTime);

      const voiceGain = audioCtx.createGain();
      voiceGain.gain.setValueAtTime(0.4, audioCtx.currentTime);

      carrierOsc.connect(voiceGain);
      subOsc.connect(voiceGain);
      detuneOsc.connect(voiceGain);

      // Connect Voice to Filter and Delay
      voiceGain.connect(filter);
      voiceGain.connect(delayNode);

      // Connect Filter -> Master Gain -> Compressor -> Analyser -> Destination
      filter.connect(masterGain);
      masterGain.connect(compressor);
      compressor.connect(analyser);
      analyser.connect(audioCtx.destination);

      carrierOsc.start();
      subOsc.start();
      detuneOsc.start();

      startGenerativeArpeggio();
    }

    async function toggleEngine() {
      if (!audioCtx) {
        initAudioGraph();
      }

      const btn = document.getElementById('power-toggle-btn');
      const pill = document.getElementById('radio-status-pill');
      const text = document.getElementById('radio-status-text');

      if (audioCtx.state === 'suspended') {
        await audioCtx.resume();
        isRunning = true;
        btn.textContent = '⏹ DISENGAGE ENGINE';
        btn.className = 'primary';
        pill.className = 'status-badge live';
        text.textContent = 'RECEIVER ON-AIR';
      } else if (audioCtx.state === 'running') {
        await audioCtx.suspend();
        isRunning = false;
        btn.textContent = '⚡ ENGAGE SYNTH ENGINE';
        btn.className = 'amber';
        pill.className = 'status-badge';
        text.textContent = 'RECEIVER STANDBY';
      }
    }

    function toggleAmbientDrone() {
      isAmbientDrone = !isAmbientDrone;
      const btn = document.getElementById('drone-mode-btn');
      if (isAmbientDrone) {
        btn.textContent = '◈ DRONE: ACTIVE';
        btn.className = 'secondary active-mode';
        if (masterGain && audioCtx) {
          masterGain.gain.setTargetAtTime(parseFloat(document.getElementById('param-vol').value) / 100, audioCtx.currentTime, 0.1);
        }
      } else {
        btn.textContent = '◈ DRONE: MUTED';
        btn.className = 'secondary';
        if (masterGain && audioCtx) {
          masterGain.gain.setTargetAtTime(0, audioCtx.currentTime, 0.1);
        }
      }
    }

    function loadPreset(idx) {
      currentPresetIdx = idx;
      const p = PRESETS[idx];
      if (!p) return;

      document.querySelectorAll('.preset-btn').forEach((b, i) => {
        if (i === idx) b.classList.add('active');
        else b.classList.remove('active');
      });

      document.getElementById('current-preset-label').textContent = p.name + ' (' + p.baseFreq.toFixed(2) + ' Hz)';

      // Update Slider Elements
      document.getElementById('param-freq').value = p.baseFreq;
      document.getElementById('val-freq').textContent = p.baseFreq + ' Hz';

      document.getElementById('param-cutoff').value = p.cutoff;
      document.getElementById('val-cutoff').textContent = p.cutoff + ' Hz';

      document.getElementById('param-res').value = p.res;
      document.getElementById('val-res').textContent = p.res;

      document.getElementById('param-lfo').value = p.lfoRate;
      document.getElementById('val-lfo').textContent = p.lfoRate + ' Hz';

      document.getElementById('param-delay').value = Math.round(p.delayTime * 1000);
      document.getElementById('val-delay').textContent = Math.round(p.delayTime * 1000) + ' ms';

      document.getElementById('param-feedback').value = Math.round(p.delayFb * 100);
      document.getElementById('val-feedback').textContent = Math.round(p.delayFb * 100) + '%';

      document.getElementById('param-noise').value = Math.round(p.noiseLvl * 100);
      document.getElementById('val-noise').textContent = Math.round(p.noiseLvl * 100) + '%';

      // Update Audio Nodes
      if (audioCtx && carrierOsc) {
        const now = audioCtx.currentTime;
        carrierOsc.type = p.type;
        carrierOsc.frequency.setTargetAtTime(p.baseFreq, now, 0.08);

        const subDiv = p.subOctave > 0 ? Math.pow(2, p.subOctave) : 1;
        subOsc.frequency.setTargetAtTime(p.baseFreq / subDiv, now, 0.08);
        detuneOsc.frequency.setTargetAtTime(p.baseFreq + 2.5, now, 0.08);

        filter.frequency.setTargetAtTime(p.cutoff, now, 0.08);
        filter.Q.setTargetAtTime(p.res, now, 0.08);
        lfoOsc.frequency.setTargetAtTime(p.lfoRate, now, 0.08);
        delayNode.delayTime.setTargetAtTime(p.delayTime, now, 0.08);
        delayFeedback.gain.setTargetAtTime(p.delayFb, now, 0.08);
        noiseGain.gain.setTargetAtTime(p.noiseLvl, now, 0.08);
      }
    }

    function updateParam(param, val) {
      if (!audioCtx) initAudioGraph();
      const num = parseFloat(val);
      const now = audioCtx.currentTime;

      switch(param) {
        case 'vol':
          document.getElementById('val-vol').textContent = val + '%';
          if (isAmbientDrone) masterGain.gain.setTargetAtTime(num / 100, now, 0.05);
          break;
        case 'freq':
          document.getElementById('val-freq').textContent = val + ' Hz';
          carrierOsc.frequency.setTargetAtTime(num, now, 0.05);
          subOsc.frequency.setTargetAtTime(num / 2, now, 0.05);
          detuneOsc.frequency.setTargetAtTime(num + 2.5, now, 0.05);
          break;
        case 'cutoff':
          document.getElementById('val-cutoff').textContent = val + ' Hz';
          filter.frequency.setTargetAtTime(num, now, 0.05);
          break;
        case 'res':
          document.getElementById('val-res').textContent = val;
          filter.Q.setTargetAtTime(num, now, 0.05);
          break;
        case 'lfo':
          document.getElementById('val-lfo').textContent = val + ' Hz';
          lfoOsc.frequency.setTargetAtTime(num, now, 0.05);
          break;
        case 'delay':
          document.getElementById('val-delay').textContent = val + ' ms';
          delayNode.delayTime.setTargetAtTime(num / 1000, now, 0.05);
          break;
        case 'feedback':
          document.getElementById('val-feedback').textContent = val + '%';
          delayFeedback.gain.setTargetAtTime(num / 100, now, 0.05);
          break;
        case 'noise':
          document.getElementById('val-noise').textContent = val + '%';
          noiseGain.gain.setTargetAtTime(num / 100, now, 0.05);
          break;
      }
    }

    // Generative Arpeggiator Loop
    function startGenerativeArpeggio() {
      if (arpeggioTimer) clearInterval(arpeggioTimer);
      arpeggioTimer = setInterval(() => {
        if (!isRunning || !audioCtx) return;
        const p = PRESETS[currentPresetIdx];
        if (p && p.arpeggiate && p.scale && p.scale.length > 0) {
          const note = p.scale[Math.floor(Math.random() * p.scale.length)];
          const now = audioCtx.currentTime;
          carrierOsc.frequency.setTargetAtTime(note, now, 0.04);
          detuneOsc.frequency.setTargetAtTime(note + 2.2, now, 0.04);
        }
      }, 350);
    }

    // Interactive Lead Note Pads
    const NOTES = [
      { name: 'C3', freq: 130.81 },
      { name: 'D3', freq: 146.83 },
      { name: 'Eb3', freq: 155.56 },
      { name: 'F3', freq: 174.61 },
      { name: 'G3', freq: 196.00 },
      { name: 'Ab3', freq: 207.65 },
      { name: 'Bb3', freq: 233.08 },
      { name: 'C4', freq: 261.63 },
      { name: 'D4', freq: 293.66 },
      { name: 'Eb4', freq: 311.13 },
      { name: 'F4', freq: 349.23 },
      { name: 'G4', freq: 392.00 }
    ];

    function renderNotePads() {
      const container = document.getElementById('pads-container');
      container.innerHTML = '';
      NOTES.forEach(n => {
        const btn = document.createElement('div');
        btn.className = 'pad-btn';
        btn.innerHTML = '<div class="pad-note">' + n.name + '</div><div class="pad-freq">' + Math.round(n.freq) + ' Hz</div>';
        btn.onmousedown = () => playLeadNote(n.freq, btn);
        btn.ontouchstart = (e) => { e.preventDefault(); playLeadNote(n.freq, btn); };
        container.appendChild(btn);
      });
    }

    function playLeadNote(freq, element) {
      if (!audioCtx) initAudioGraph();
      if (audioCtx.state === 'suspended') audioCtx.resume();

      element.classList.add('pressed');
      setTimeout(() => element.classList.remove('pressed'), 250);

      const osc = audioCtx.createOscillator();
      const gain = audioCtx.createGain();
      osc.type = 'sawtooth';
      osc.frequency.setValueAtTime(freq, audioCtx.currentTime);

      gain.gain.setValueAtTime(0.35, audioCtx.currentTime);
      gain.gain.exponentialRampToValueAtTime(0.001, audioCtx.currentTime + 0.8);

      osc.connect(gain);
      gain.connect(filter);
      gain.connect(delayNode);

      osc.start();
      osc.stop(audioCtx.currentTime + 0.85);
    }

    // Canvas Visualizer Loop
    function setVizMode(mode) {
      vizMode = mode;
      document.getElementById('btn-mode-fft').className = mode === 'fft' ? 'secondary active-mode' : 'secondary';
      document.getElementById('btn-mode-wave').className = mode === 'wave' ? 'secondary active-mode' : 'secondary';
    }

    function initVisualizer() {
      const canvas = document.getElementById('viz-canvas');
      const ctx = canvas.getContext('2d');
      const dpr = window.devicePixelRatio || 1;

      function resize() {
        canvas.width = canvas.clientWidth * dpr;
        canvas.height = canvas.clientHeight * dpr;
      }
      resize();
      window.addEventListener('resize', resize);

      const bufferLength = 512;
      const dataArray = new Uint8Array(bufferLength);

      function draw() {
        requestAnimationFrame(draw);

        const w = canvas.width;
        const h = canvas.height;

        // Dark background with persistence trail
        ctx.fillStyle = 'rgba(2, 4, 8, 0.25)';
        ctx.fillRect(0, 0, w, h);

        if (!analyser) {
          // Idle ambient radar scanline
          const t = Date.now() * 0.002;
          ctx.strokeStyle = '#142036';
          ctx.lineWidth = 2 * dpr;
          ctx.beginPath();
          ctx.moveTo(0, h / 2);
          for (let x = 0; x < w; x += 10) {
            ctx.lineTo(x, h / 2 + Math.sin(x * 0.01 + t) * 12 * dpr);
          }
          ctx.stroke();
          return;
        }

        if (vizMode === 'fft') {
          analyser.getByteFrequencyData(dataArray);
          const barCount = 64;
          const barWidth = (w / barCount) - (2 * dpr);

          for (let i = 0; i < barCount; i++) {
            const val = dataArray[i * 4] || 0;
            const barHeight = (val / 255) * (h * 0.85);
            const x = i * (barWidth + (2 * dpr));
            const y = h - barHeight;

            const grad = ctx.createLinearGradient(0, y, 0, h);
            grad.addColorStop(0, '#00FFA3');
            grad.addColorStop(0.5, '#00E5FF');
            grad.addColorStop(1, '#005577');

            ctx.fillStyle = grad;
            ctx.fillRect(x, y, barWidth, barHeight);

            // Glowing Peak Cap
            ctx.fillStyle = '#FFFFFF';
            ctx.fillRect(x, y - (2 * dpr), barWidth, 2 * dpr);
          }
        } else {
          // Oscilloscope Waveform Mode
          analyser.getByteTimeDomainData(dataArray);
          ctx.lineWidth = 2.5 * dpr;
          ctx.strokeStyle = '#00FFA3';
          ctx.shadowBlur = 10;
          ctx.shadowColor = '#00FFA3';
          ctx.beginPath();

          const sliceWidth = w / bufferLength;
          let x = 0;

          for (let i = 0; i < bufferLength; i++) {
            const v = dataArray[i] / 128.0;
            const y = (v * h) / 2;

            if (i === 0) ctx.moveTo(x, y);
            else ctx.lineTo(x, y);

            x += sliceWidth;
          }

          ctx.stroke();
          ctx.shadowBlur = 0; // reset
        }
      }

      draw();
    }

    function broadcastRadioFreq() {
      const p = PRESETS[currentPresetIdx];
      const freq = document.getElementById('param-freq').value;
      window.parent.postMessage({
        type: 'ZOTH_BROADCAST',
        message: '[ZOTH-RADIO] Now tuning darknet station: ' + p.name + ' (' + freq + ' Hz) • Procedural WebAudio'
      }, '*');
      alert('Radio station tuning broadcast to ZothNet mesh.');
    }

    // Startup
    renderNotePads();
    initVisualizer();
  </script>
</body>
</html>
`
