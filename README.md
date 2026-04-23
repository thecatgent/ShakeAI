# Snake AI — Genetic Algorithm Trainer

A web-based Snake game where snakes are controlled by neural networks trained via a genetic algorithm. Built entirely in Go (stdlib only) with an HTML5 Canvas pixel-art frontend.

## Run

```bash
go run ./cmd/server
```

Open http://localhost:8080 in your browser.

## Hotkeys

| Key | Action |
|-----|--------|
| `Space` / `p` | Play / Resume |
| `P` (shift) | Pause |
| `s` | Stop & Reset |
| `Esc` | Close settings panel |

## Algorithm

### Neural Network
- **Architecture**: 28 inputs → N hidden (ReLU) → 4 outputs (softmax)
- **Inputs**: 8 directional rays (up/down/left/right + 4 diagonals), each providing wall distance, food distance, and body distance (all as 1/dist), plus a 4-value direction one-hot
- **Output**: argmax selects next move direction

### Genetic Algorithm
- **Population**: 100 snakes per generation (configurable 10–500)
- **Fitness**: `steps_survived + score² × 500`
- **Selection**: top 20% elites pass unchanged; remainder created via single-point crossover from two elite parents
- **Mutation**: Gaussian noise (configurable stddev) applied per weight with configurable probability
- **Cycle**: all snakes run until dead, then next generation spawns immediately

### Step Limit
Each snake gets `step_limit_base + 100 × score` steps before being forcibly killed, preventing infinite loops while rewarding food collection.

## Settings

Accessible via ⚙ SETTINGS button:

| Setting | Default | Range |
|---------|---------|-------|
| Population size | 100 | 10–500 |
| Mutation rate | 0.05 | 0–0.20 |
| Mutation strength | 0.10 | 0.01–0.50 |
| Step limit base | 200 | 50–500 |
| Grid size | 20×20 | 10/15/20/30 |
| Hidden neurons | 16 | 4–128 |
| Simulation speed | 30 fps | 1–60 |

Click **APPLY & RESTART** to reset the GA with new settings.

## File Layout

```
cmd/server/main.go          HTTP server, API endpoints
internal/game/snake.go      Snake, Point, Direction, collision logic
internal/game/world.go      World: manages population for one generation
internal/nn/network.go      Neural network forward pass (ReLU + softmax)
internal/ga/ga.go           Genetic algorithm: selection, crossover, mutation
internal/sim/sim.go         Simulation loop goroutine, state broadcast
web/index.html              Canvas, top bar, sidebar, settings overlay
web/game.js                 Rendering loop, API polling, button handlers
web/style.css               8-bit pixel-art CSS (Press Start 2P font)
```

## API

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/state` | GET | Current simulation state (JSON) |
| `/api/control` | POST | `{"cmd":"play"\|"pause"\|"stop"}` |
| `/api/settings` | POST | Update settings and restart |

No external Go dependencies — stdlib only.
