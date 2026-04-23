'use strict';

const CELL = 28;
const GAP = 2;
const GRID_PX = 600;

const canvas = document.getElementById('game-canvas');
const ctx = canvas.getContext('2d');
ctx.imageSmoothingEnabled = false;

const sparkCanvas = document.getElementById('sparkline');
const sparkCtx = sparkCanvas.getContext('2d');

// ── State ──────────────────────────────────────────────────────────────────
let state = null;
let foodBlink = true;
let pollHandle = null;

// ── Polling ────────────────────────────────────────────────────────────────
async function fetchState() {
  try {
    const res = await fetch('/api/state');
    state = await res.json();
  } catch (e) {
    // server not ready yet
  }
}

function startPolling() {
  if (pollHandle) return;
  pollHandle = setInterval(async () => {
    await fetchState();
    render();
  }, 16);
}

// Blink food every 400 ms
setInterval(() => { foodBlink = !foodBlink; }, 400);

// ── Rendering ──────────────────────────────────────────────────────────────
function cellSize(gridSize) {
  return Math.floor((GRID_PX - (gridSize - 1) * GAP) / gridSize);
}

function cellOrigin(idx, cs) {
  return idx * (cs + GAP);
}

function render() {
  ctx.fillStyle = '#000';
  ctx.fillRect(0, 0, canvas.width, canvas.height);

  if (!state || !state.snakes) {
    drawIdleScreen();
    return;
  }

  const gridSize = deriveGridSize(state);
  const cs = cellSize(gridSize);

  drawGrid(gridSize, cs);

  // Dead snakes first (30% opacity)
  for (const sn of state.snakes) {
    if (!sn.alive) drawSnake(sn, cs, 0.30);
  }
  // Alive snakes on top
  for (const sn of state.snakes) {
    if (sn.alive) drawSnake(sn, cs, 1.0);
  }

  drawFood(state.food, cs);
  drawHUD(state, gridSize, cs);
  drawSidebarStats(state);
  drawSparkline(state.avg_fitness_history);
}

function deriveGridSize(s) {
  // Infer grid size from the canvas — server sends snakes with positions; we
  // detect max position + 1, fallback to 20.
  let max = 19;
  for (const sn of s.snakes) {
    for (const p of (sn.body || [])) {
      if (p.X > max) max = p.X;
      if (p.Y > max) max = p.Y;
    }
  }
  if (s.food) {
    if (s.food.X > max) max = s.food.X;
    if (s.food.Y > max) max = s.food.Y;
  }
  return max + 1;
}

function drawGrid(gridSize, cs) {
  ctx.fillStyle = '#111';
  for (let x = 0; x < gridSize; x++) {
    for (let y = 0; y < gridSize; y++) {
      const px = cellOrigin(x, cs);
      const py = cellOrigin(y, cs);
      ctx.fillRect(px, py, cs, cs);
    }
  }
}

function drawSnake(sn, cs, alpha) {
  if (!sn.body || sn.body.length === 0) return;
  ctx.save();
  ctx.globalAlpha = alpha;

  const baseColor = sn.color || '#00ff00';

  // Body
  ctx.fillStyle = baseColor;
  for (let i = 1; i < sn.body.length; i++) {
    const p = sn.body[i];
    ctx.fillRect(cellOrigin(p.X, cs), cellOrigin(p.Y, cs), cs, cs);
  }

  // Head — brighter + outline
  const { X: hx, Y: hy } = sn.body[0];
  const hpx = cellOrigin(hx, cs);
  const hpy = cellOrigin(hy, cs);
  ctx.fillStyle = brighten(baseColor, 0.35);
  ctx.fillRect(hpx, hpy, cs, cs);
  ctx.strokeStyle = baseColor;
  ctx.lineWidth = 2;
  ctx.strokeRect(hpx + 1, hpy + 1, cs - 2, cs - 2);

  ctx.restore();
}

function drawFood(food, cs) {
  if (!food) return;
  const x = food.X;
  const y = food.Y;
  if (foodBlink) {
    ctx.fillStyle = '#ff2020';
    ctx.fillRect(cellOrigin(x, cs), cellOrigin(y, cs), cs, cs);
    ctx.fillStyle = '#ff8888';
    ctx.fillRect(cellOrigin(x, cs) + 4, cellOrigin(y, cs) + 4, cs - 8, cs - 8);
  }
}

function drawHUD(s, gridSize, cs) {
  ctx.save();
  ctx.font = '9px "Press Start 2P"';
  ctx.fillStyle = '#fff';

  // Top-left: GEN / ALIVE
  const genTxt = `GEN: ${String(s.gen).padStart(3, '0')}`;
  const aliveTxt = `ALIVE: ${s.alive}/${s.population}`;
  ctx.fillText(genTxt, 6, 14);
  ctx.fillText(aliveTxt, 6, 28);

  // Top-right: BEST SCORE / BEST FITNESS
  const scoreTxt = `BEST: ${s.best_score}`;
  const fitTxt = `FIT: ${formatFit(s.best_fitness)}`;
  ctx.textAlign = 'right';
  ctx.fillText(scoreTxt, GRID_PX - 6, 14);
  ctx.fillText(fitTxt, GRID_PX - 6, 28);

  ctx.restore();
}

function drawIdleScreen() {
  ctx.save();
  ctx.fillStyle = '#333';
  ctx.font = '10px "Press Start 2P"';
  ctx.textAlign = 'center';
  ctx.fillText('PRESS PLAY TO START', GRID_PX / 2, GRID_PX / 2);
  ctx.restore();
}

function drawSidebarStats(s) {
  document.getElementById('stat-gen').textContent = s.gen || '--';
  document.getElementById('stat-alive').textContent =
    s.population ? `${s.alive}/${s.population}` : '--';
  document.getElementById('stat-score').textContent = s.best_score ?? '--';
  document.getElementById('stat-fit').textContent = s.best_fitness ? formatFit(s.best_fitness) : '--';
}

function drawSparkline(history) {
  const w = sparkCanvas.width;
  const h = sparkCanvas.height;
  sparkCtx.fillStyle = '#000';
  sparkCtx.fillRect(0, 0, w, h);

  if (!history || history.length < 2) return;

  const recent = history.slice(-60);
  const max = Math.max(...recent, 1);
  const min = Math.min(...recent, 0);
  const range = max - min || 1;

  sparkCtx.strokeStyle = '#fff';
  sparkCtx.lineWidth = 1;
  sparkCtx.beginPath();
  for (let i = 0; i < recent.length; i++) {
    const px = (i / (recent.length - 1)) * w;
    const py = h - ((recent[i] - min) / range) * (h - 2) - 1;
    if (i === 0) sparkCtx.moveTo(px, py);
    else sparkCtx.lineTo(px, py);
  }
  sparkCtx.stroke();
}

// ── Helpers ────────────────────────────────────────────────────────────────
function brighten(hex, amount) {
  const r = parseInt(hex.slice(1, 3), 16);
  const g = parseInt(hex.slice(3, 5), 16);
  const b = parseInt(hex.slice(5, 7), 16);
  const clamp = v => Math.min(255, Math.round(v + 255 * amount));
  return `rgb(${clamp(r)},${clamp(g)},${clamp(b)})`;
}

function formatFit(v) {
  if (v >= 1000000) return (v / 1000000).toFixed(1) + 'M';
  if (v >= 1000) return (v / 1000).toFixed(1) + 'K';
  return Math.round(v).toString();
}

// ── API calls ──────────────────────────────────────────────────────────────
async function control(cmd) {
  await fetch('/api/control', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ cmd }),
  });
}

// ── Button handlers ────────────────────────────────────────────────────────
document.getElementById('btn-play').addEventListener('click', async () => {
  await control('play');
  startPolling();
});

document.getElementById('btn-pause').addEventListener('click', async () => {
  await control('pause');
});

document.getElementById('btn-stop').addEventListener('click', async () => {
  await control('stop');
  state = null;
  render();
});

document.getElementById('btn-settings').addEventListener('click', () => {
  document.getElementById('settings-overlay').classList.remove('hidden');
});

// ── Settings panel ─────────────────────────────────────────────────────────
const sliderMap = [
  ['s-pop',      's-pop-val',      v => parseInt(v)],
  ['s-mut-rate', 's-mut-rate-val', v => parseFloat(v).toFixed(2)],
  ['s-mut-str',  's-mut-str-val',  v => parseFloat(v).toFixed(2)],
  ['s-steps',    's-steps-val',    v => parseInt(v)],
  ['s-fps',      's-fps-val',      v => parseInt(v)],
];

for (const [id, valId, fmt] of sliderMap) {
  const el = document.getElementById(id);
  const valEl = document.getElementById(valId);
  el.addEventListener('input', () => { valEl.textContent = fmt(el.value); });
}

document.getElementById('s-apply').addEventListener('click', async () => {
  const settings = {
    pop_size:        parseInt(document.getElementById('s-pop').value),
    mutation_rate:   parseFloat(document.getElementById('s-mut-rate').value),
    mutation_stddev: parseFloat(document.getElementById('s-mut-str').value),
    step_limit_base: parseInt(document.getElementById('s-steps').value),
    grid_size:       parseInt(document.getElementById('s-grid').value),
    hidden_size:     parseInt(document.getElementById('s-hidden').value),
    fps:             parseInt(document.getElementById('s-fps').value),
  };
  await fetch('/api/settings', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(settings),
  });
  document.getElementById('settings-overlay').classList.add('hidden');
  startPolling();
});

function closeSettings() {
  document.getElementById('settings-overlay').classList.add('hidden');
}

document.getElementById('s-close').addEventListener('click', closeSettings);

document.getElementById('settings-overlay').addEventListener('click', e => {
  if (e.target === document.getElementById('settings-overlay')) closeSettings();
});

document.addEventListener('keydown', e => {
  if (e.key === 'Escape') closeSettings();
});

// ── Keyboard shortcuts ─────────────────────────────────────────────────────
document.addEventListener('keydown', e => {
  if (e.target.tagName === 'INPUT' || e.target.tagName === 'SELECT') return;
  if (e.key === ' ' || e.key === 'p') {
    control('play');
    startPolling();
  } else if (e.key === 'P') {
    control('pause');
  } else if (e.key === 's') {
    control('stop');
    state = null;
    render();
  }
});

// ── Initial render ─────────────────────────────────────────────────────────
render();
startPolling();
