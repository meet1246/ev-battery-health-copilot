# 🔋 EV Battery Health Copilot

> Full-stack AI agent for electric-vehicle battery telemetry analysis — **Go · React · TypeScript · LLM**.

**EV Battery Health Copilot is a full-stack AI agent that analyzes electric vehicle battery telemetry, calculates battery health and degradation risk, detects thermal and charging stress patterns, and generates explainable recommendations through a React dashboard.**

> ⚠️ **Educational project.** It uses **synthetic / sample telemetry** (a generated CSV) — not real vehicle data — and is **not** a manufacturer-certified diagnosis.

---

## Demo in 60 seconds

```bash
# 1 — backend
cd backend && go run ./cmd/server
# 2 — frontend (second terminal)
cd frontend && npm install && npm run dev
```

Open **http://localhost:5173** → drag **`backend/data/sample_ev_data.csv`** onto the
upload card → click **Analyze Battery Data**. You'll see the battery health score,
telemetry charts, risk factors, and an AI report. Then **ask the agent** a question,
**save** the report, **compare** two sessions, and **export a PDF** — all with **no
OpenAI key** (a deterministic mock generates the report).

---

## Why this project matters

EVs are increasingly **software-defined vehicles**, and the battery is the single biggest factor in their cost, range, and resale value. This project models the kind of analytics an automaker or fleet operator runs over **automotive telemetry**:

- **EV battery health** — turning raw time-series into one defensible health score.
- **Charging behavior** — distinguishing gentle Level 2 charging from repeated DC fast charging.
- **Thermal stress** — flagging high-temperature events that accelerate degradation.
- **Predictive maintenance** — surfacing risk factors before they become failures.
- **Explainable AI** — pairing deterministic scoring with an LLM that explains *why*, and never invents numbers.

It demonstrates the full loop: **ingest telemetry → compute metrics in Go → explain with an LLM → present in a polished dashboard.**

## Key features

- 📤 **CSV telemetry upload** with a strict schema and per-row validation.
- 🧮 **Deterministic analysis engine (Go):** battery health score, risk level, estimated degradation, and thermal / charging / SOC stress scores.
- 🧠 **Deterministic risk engine** that explains *why* the score is what it is (severity, evidence, recommendation).
- 🤖 **Explainable AI agent** (OpenAI, with a deterministic **mock fallback** so it runs with no API key) that turns the structured analysis into a plain-language report.
- 💬 **Ask-the-Agent Q&A** grounded in the latest analysis.
- 📊 **React dashboard** with Recharts time-series + stress charts, score cards, and risk factors.
- 💾 **Saved reports** persisted to SQLite, with a dedicated reports page.
- 🔀 **Compare two sessions** side by side (health, degradation, charging, temperature, SOC).
- 📄 **PDF report export** of the score, metrics, risk factors, and AI report.
- 🐳 **Docker Compose** for one-command full-stack startup.
- 🛡️ Standardized error contract, structured logging, **51 backend tests**, fully typed frontend.

## Tech stack

| Layer | Technology |
| --- | --- |
| Backend | Go + [Gin](https://github.com/gin-gonic/gin) |
| Analysis | Pure Go (no ML libs) — transparent, testable rules |
| AI agent | OpenAI Chat Completions + deterministic mock fallback |
| Database | SQLite via [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite) (pure Go, no CGO) |
| Frontend | React + Vite + TypeScript |
| Styling | Tailwind CSS |
| Charts | Recharts |
| Routing | React Router |

## Architecture overview

```
 React (Vite + TS)  ──HTTP / JSON──►  Go API (Gin)
   • dashboard, charts                  ├─ parser    CSV → records + validation
   • score cards, risk list             ├─ analyzer  metrics, stress, health, risk
   • AI report + chat                   ├─ risk      deterministic risk factors
   • saved reports page                 ├─ agent     LLM report + Q&A (mock fallback)
                                        └─ storage   SQLite saved reports
```

The backend owns **all** computation; the LLM only *explains* the numbers. Full detail in [`docs/architecture.md`](docs/architecture.md).

## How the AI agent works

1. The **Go backend computes everything first** — health score, risk level, stress scores, degradation, and risk factors. The LLM never calculates or alters a value.
2. The agent receives the structured analysis + risk factors as JSON, under a strict system prompt (use only the provided data, invent no numbers, include an educational disclaimer).
3. **With `OPENAI_API_KEY` set**, it calls OpenAI and parses a strict-JSON report. **Without a key — or on any API/parse failure — a deterministic mock agent** produces a grounded report from the same data, so the app always works.
4. **Ask-the-Agent** answers follow-up questions grounded in the latest analysis (same OpenAI / mock split, with the same "no invented data" guardrails).

## How the battery scoring works

- **Battery health score (0–100):** starts at 100 and subtracts **tiered penalties** for max/avg battery temperature, DC fast-charging frequency, time above 80% / below 10% SOC, peak charging power, and mileage. Clamped to `[0, 100]`.
- **Risk level:** Excellent (90–100) · Good (75–89) · Medium Risk (60–74) · High Risk (40–59) · Critical (0–39).
- **Stress scores (0–100):** *thermal*, *charging*, and *SOC* — weighted indicators of **where** the stress comes from.
- **Estimated degradation %:** an educational estimate combining mileage with the observed stress.

Full rules and thresholds: [`docs/scoring-system.md`](docs/scoring-system.md). **Educational, not manufacturer-certified.**

## Screenshots

> Captured from the running app — see [`demo/demo_script.md`](demo/demo_script.md). Drop PNGs into [`demo/screenshots/`](demo/screenshots/).

| View | File |
| --- | --- |
| Dashboard after analysis (score summary + metrics) | `demo/screenshots/dashboard-analysis.png` |
| Telemetry charts (SOC / temp / power / stress) | `demo/screenshots/dashboard-charts.png` |
| Ask-the-Agent conversation | `demo/screenshots/agent-chat.png` |
| Saved Reports page | `demo/screenshots/saved-reports.png` |
| Session comparison | `demo/screenshots/session-comparison.png` |
| Exported PDF report | `demo/screenshots/pdf-report-preview.png` |

## Demo flow

1. Start the backend and frontend (below).
2. Open the dashboard → the badge reads **Backend connected**.
3. Upload [`backend/data/sample_ev_data.csv`](backend/data/sample_ev_data.csv) → click **Analyze Battery Data**.
4. Review the **score cards**, **metric grid**, and **charts**.
5. Read the **AI Copilot report**; ask a follow-up question in the chat.
6. **Save** the report → open the **Saved Reports** page → open / delete a report.

Step-by-step script: [`demo/demo_script.md`](demo/demo_script.md). Example output: [`demo/sample_report.md`](demo/sample_report.md).

---

## Setup instructions

**Prerequisites:** [Go](https://go.dev/dl/) 1.26+ · [Node.js](https://nodejs.org/) 18+ (tested on Node 24). No C compiler or external database needed.

### Backend (terminal 1)

```bash
cd backend
cp .env.example .env       # optional — defaults work without it
go mod tidy                # first run only
go run ./cmd/server        # http://localhost:8080
```

### Frontend (terminal 2)

```bash
cd frontend
npm install                # first run only
npm run dev                # http://localhost:5173
```

Open **http://localhost:5173**. The app runs fully **without** an OpenAI key (the AI report uses a deterministic mock).

> On Windows PowerShell, use `Copy-Item .env.example .env` instead of `cp`.

### Run with Docker (optional)

```bash
docker compose up --build
```

Frontend → **http://localhost:5173**, backend → **http://localhost:8080**. Saved
reports persist in the `backend-data` volume. To use OpenAI instead of the mock,
export `OPENAI_API_KEY` and uncomment it in `docker-compose.yml`.

## Environment variables

Backend (`backend/.env` — all optional; defaults work out of the box):

| Variable | Default | Purpose |
| --- | --- | --- |
| `PORT` | `8080` | API server port |
| `FRONTEND_ORIGIN` | `http://localhost:5173` | Allowed CORS origin |
| `OPENAI_API_KEY` | *(empty)* | Enables the OpenAI agent; empty → deterministic mock |
| `OPENAI_MODEL` | `gpt-4o-mini` | Chat model used when a key is set |
| `DATABASE_PATH` | `./data/reports.db` | SQLite file for saved reports |

Frontend (`frontend/.env` — optional):

| Variable | Default | Purpose |
| --- | --- | --- |
| `VITE_API_BASE_URL` | `http://localhost:8080` | Backend base URL the dashboard calls |

Copy `.env.example` → `.env` in each folder. **Secrets are never committed and never logged.**

## Backend commands

From `backend/` (a `Makefile` is provided; use the `go` commands directly if `make` isn't installed):

| Make | Equivalent | Purpose |
| --- | --- | --- |
| `make run` | `go run ./cmd/server` | Start the API |
| `make test` | `go test ./...` | Run all 51 tests |
| `make build` | `go build -o bin/server ./cmd/server` | Build the binary |
| `make tidy` | `go mod tidy` | Sync dependencies |

## Frontend commands

From `frontend/`:

| Command | Purpose |
| --- | --- |
| `npm run dev` | Start the Vite dev server |
| `npm run build` | Type-check + production build |
| `npm run preview` | Preview the production build |
| `npm run typecheck` | Type-check only (`tsc --noEmit`) |

## API endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| GET | `/api/health` | Service status |
| POST | `/api/upload` | Validate + parse a CSV |
| POST | `/api/analyze` | Parse + analyze + risk factors + AI report |
| POST | `/api/compare` | Compare two CSVs side by side |
| POST | `/api/ask` | Ask a question about the latest analysis |
| POST | `/api/reports` | Save the latest analysis |
| GET | `/api/reports` | List saved reports |
| GET | `/api/reports/:id` | Get a full saved report |
| DELETE | `/api/reports/:id` | Delete a saved report |

Full request / response / error formats: [`docs/api.md`](docs/api.md). Every failure returns the standardized envelope `{ "success": false, "error": "...", "details": [] }`.

## Sample CSV format

The upload accepts a CSV with **exactly** these columns, in this order:

```
timestamp,soc,battery_temp,voltage,current,charging_power,outside_temp,mileage,charger_type
2026-06-01T08:00:00Z,46.9,21.6,373.8,19.5,7.30,18.2,12450.0,LEVEL_2
```

| Column | Type | Valid range / notes |
| --- | --- | --- |
| `timestamp` | datetime | RFC3339 (`2026-06-01T18:00:00Z`) or `2026-06-01 18:00` |
| `soc` | float | State of charge %, `0–100` |
| `battery_temp` | float | °C, `−30 … 80` |
| `voltage` | float | Pack volts, `> 0` |
| `current` | float | Amps (negative = discharge) |
| `charging_power` | float | kW, `≥ 0` |
| `outside_temp` | float | °C, `−50 … 60` |
| `mileage` | float | km, `≥ 0` |
| `charger_type` | enum | `LEVEL_1` · `LEVEL_2` · `DC_FAST` |

A ready-made 126-row sample lives at [`backend/data/sample_ev_data.csv`](backend/data/sample_ev_data.csv) (a realistic day: L2 charging, a commute, a DC-fast session with thermal rise, idle, and an L1 trickle).

## Testing

```bash
# backend — 51 tests (parser, analyzer, risk, agent, ask, storage, API, compare)
cd backend && go test ./...

# frontend — type-check + production build
cd frontend && npm run build
```

Tests use the mock agent, an HTTP stub server, and a temp SQLite file, so **no network, API key, or external database is required.**

## Troubleshooting

| Symptom | Fix |
| --- | --- |
| **"Backend unavailable"** badge | Start the API (`cd backend && go run ./cmd/server`); make sure nothing else uses port 8080. |
| **CORS errors** in the browser console | Set `FRONTEND_ORIGIN` to the exact dev URL (default `http://localhost:5173`) and restart the backend. |
| **AI report shows "Mock agent"** | Expected without a key. Set `OPENAI_API_KEY` in `backend/.env` to use OpenAI (the mock works fine otherwise). |
| **SQLite / "storage unavailable"** | Ensure `DATABASE_PATH`'s folder is writable; the DB auto-creates. Delete `backend/data/reports.db` to reset. The server still runs (reports disabled) if the DB can't open. |
| **Invalid CSV** | Headers must match exactly; `charger_type` ∈ {`LEVEL_1`,`LEVEL_2`,`DC_FAST`}. The upload error lists the exact problem. |
| **`go` not found** right after install | Open a new terminal so `go` is on PATH. |

## Future improvements

- Containerized deploy (Docker Compose: static frontend + Go binary).
- Per-user accounts and multi-session history.
- Charts on saved reports + side-by-side report comparison.
- Streaming LLM responses in the chat.
- UI-configurable scoring thresholds.
- CI (GitHub Actions running `go test` and `npm run build`).

## Resume bullet examples

- Built a full-stack **EV battery telemetry analysis platform** using **Go, React, TypeScript, and an LLM agent**.
- Designed a **Go-based analysis engine** to calculate battery health, degradation risk, thermal stress, charging stress, and SOC stress from CSV telemetry.
- Implemented an **explainable AI report generator** that converts structured battery analytics into practical maintenance recommendations, with a deterministic mock fallback so it runs without an API key.
- Built a **React dashboard** with telemetry charts, risk-factor explanations, saved reports (SQLite), and follow-up AI Q&A.
- Hardened the service with a **standardized error contract, structured logging, and 51 automated tests** across parser, analyzer, risk engine, agent, storage, API, and comparison layers; containerized with Docker Compose.

---

Built phase by phase as a portfolio project. See [`docs/`](docs/) for architecture, API, and scoring details, and [`demo/`](demo/) for the demo script, a sample report, and a recruiter pitch.
