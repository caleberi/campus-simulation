# Campus Student Day Simulation

Hybrid campus simulator: a **Go** engine runs Dijkstra pathfinding, life events, an MDP, and **parallel tabular Q-learning** (goroutine worker pool). A **Vite + Three.js** UI renders the campus and plays back day timelines from the API.

## Quick start

Terminal 1 — Go sim engine:

```bash
go run ./cmd/server -addr :8080
```

Terminal 2 — web UI:

```bash
cd web
npm install
npm run dev
```

Open the Vite URL (default http://127.0.0.1:5173). The dev server proxies `/api` to `:8080`.

## What it does

1. Loads sample campus GeoJSON + course CSV from [`data/`](data/).
2. **Train** runs N episodes with 15 agents in parallel workers (`GOMAXPROCS`), updating per-agent Q-tables.
3. **Run live day** asks Go for a full-day timeline; Three.js scrubs/plays agent motion (no JS pathfinding/RL).

## API

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/api/health` | Liveness |
| GET/POST | `/api/map` | Read map / upload GeoJSON |
| POST | `/api/timetable` | Upload CSV timetable |
| POST | `/api/train` | Parallel Q-learning |
| GET | `/api/policies` | Per-agent policy summaries |
| POST | `/api/day` | Day rollout timeline |

### Timetable CSV columns

`course_id,course_name,building_id,start_time,end_time,days`

`building_id` must match a GeoJSON point `id` (e.g. `ENG`, `SCI`, `LIB`).

### GeoJSON

- Point features: `properties.id`, `type` (`building` \| `intersection`), optional `name`, `locationType`
- LineString features: walkways with optional `weight`

### Reward weights (train / day body)

`attend`, `late`, `miss`, `sleep`, `social`, `fatigue`, `travel`, `dayBonus`, `attendTarget`

Changing weights reshapes the reward function; retrain to adapt policies.

## Parallelism

Inside each training episode, agents are fanned out across a bounded worker pool (`internal/rl/pool.go`). Each agent owns its Q-table and local event RNG so workers do not contend. Episode metrics aggregate after `WaitGroup`.

## Tests

```bash
go test ./...
```
