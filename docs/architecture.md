# Architecture

EV Battery Health Copilot is a full-stack application split into a **Go API** and
a **React dashboard**. The backend owns all telemetry validation, analysis, and
AI orchestration; the frontend is a thin, presentational client. The LLM only
*explains* the numbers — it never computes or alters them.

## 1. System diagram

```
┌───────────────────────────┐        HTTP / JSON        ┌──────────────────────────────────────────┐
│        React Frontend      │  ──────────────────────►  │                 Go API (Gin)               │
│        (Vite + TS)         │  ◄──────────────────────  │                                            │
│                            │                           │   ┌────────────────────────────────────┐   │
│  • Dashboard (upload)      │                           │   │  parser   CSV → records + validate │   │
│  • Score cards / metrics   │                           │   └─────────────────┬──────────────────┘   │
│  • Recharts visualizations │                           │                     ▼                      │
│  • Risk factors            │                           │   ┌────────────────────────────────────┐   │
│  • AI report + chat        │                           │   │  analyzer  metrics · stress · health│  │
│  • Saved reports page      │                           │   └─────────────────┬──────────────────┘   │
│                            │                           │            ┌────────┴─────────┐            │
└───────────────────────────┘                           │            ▼                  ▼            │
                                                         │   ┌──────────────┐   ┌──────────────────┐  │
                                                         │   │  risk engine │   │   agent (LLM)    │  │
                                                         │   │  risk factors│   │  report + Q&A     │  │
                                                         │   └──────────────┘   │  (mock fallback)  │  │
                                                         │                      └──────────────────┘  │
                                                         │                     │                      │
                                                         │                     ▼                      │
                                                         │   ┌────────────────────────────────────┐   │
                                                         │   │  storage   SQLite saved reports     │  │
                                                         │   └────────────────────────────────────┘   │
                                                         └──────────────────────────────────────────┘
```

In one line:
**React frontend → Go API → parser → analyzer → risk engine → LLM agent (OpenAI or mock) → SQLite storage.**

## 2. Frontend responsibilities (`frontend/src/`)

- Render the dashboard: upload card, score cards, metric grid, charts, risk factors, AI report, and chat.
- Validate input client-side (`.csv` only; block submit with no file).
- Call the API through typed clients in `api/` (`healthApi`, `batteryApi`, `reportsApi`); **never** embed business logic.
- Manage UI state (loading / success / empty / error) and routing (`/` dashboard, `/reports`).
- Display, never compute — all numbers come from the backend.

| Path | Responsibility |
| --- | --- |
| `pages/Dashboard.tsx` | Orchestrates upload → analyze → results. |
| `pages/ReportsPage.tsx` | Saved-reports master/detail view. |
| `components/` | Presentational pieces (cards, charts, badges, chat, lists). |
| `api/` | Typed HTTP clients. |
| `types/` | Shared TypeScript types mirroring the Go models. |

## 3. Backend responsibilities (`backend/`)

- Expose a small, versioned HTTP API (`/api/...`) with CORS for the dashboard.
- Own every computation; return a **standardized error envelope** on failure.
- Keep the latest analysis in memory for the chat, and persist saved reports to SQLite.
- Structured logging; graceful startup/shutdown; never log secrets.

| Path | Responsibility |
| --- | --- |
| `cmd/server/main.go` | Entry point: config, DB open, server, graceful shutdown. |
| `internal/api/` | Gin routes + handlers (health, upload, analyze, compare, ask, reports). |
| `internal/config/` | Env-based configuration with safe defaults. |
| `internal/middleware/` | CORS. |
| `internal/models/` | Shared data types + standardized `ErrorResponse`. |

## 4. Parser responsibilities (`internal/parser`)

- Read CSV with the standard library (`encoding/csv`); trim whitespace.
- Enforce the **exact header schema** and reject structurally invalid files (empty, wrong/missing headers) with clear messages.
- Validate every field per row (SOC range, temp ranges, voltage > 0, charger enum, timestamp formats, etc.) and return **row-specific** validation errors — never silently dropping bad rows.
- Keep parsing (mechanics) separate from validation (rules).

## 5. Analyzer responsibilities (`internal/analyzer`)

- Compute aggregate metrics: temp/SOC min·max·avg, fast-charging / high-temp / low-SOC event counts, time above 80% / below 10%, avg·max charging power.
- Compute three 0–100 **stress scores** (thermal, charging, SOC).
- Compute the **battery health score** (tiered penalties, clamped 0–100), the **risk level**, and an educational **degradation estimate**.
- Be **deterministic** and division-by-zero safe; reject empty input.

## 6. Risk engine responsibilities (`internal/risk`)

- Inspect the `BatteryAnalysis` and emit human-readable **risk factors** (title, severity, evidence, recommendation, category).
- Cover thermal, charging, SOC, and mileage/degradation rules; add a positive "healthy usage" factor when warranted.
- Be deterministic, produce **no duplicate factors**, and keep recommendation wording separate from rule logic.

## 7. LLM agent responsibilities (`internal/agent`)

- Turn the structured analysis + risk factors into a plain-language **report**, and answer follow-up **questions** — using only the provided data.
- Prefer **OpenAI** when `OPENAI_API_KEY` is set; otherwise use a deterministic **mock**.
- **Never fail the request:** any OpenAI/parse error falls back to the mock. Always attach the canonical educational disclaimer.
- Never compute or change a score.

## 8. Storage responsibilities (`internal/storage`)

- Persist saved reports in **SQLite** (pure-Go `modernc.org/sqlite` — no CGO).
- Initialize the schema on startup; **fail gracefully** (the server keeps running, report endpoints return a clear error, if the DB can't open).
- Store analysis / risk factors / agent report as JSON; expose typed `Save`, `List`, `Get`, `Delete`.

## Configuration

All configuration flows through environment variables with safe defaults, so the
app runs with zero setup. See `backend/.env.example` and `frontend/.env.example`.
Secrets (the OpenAI API key) are never committed and never logged.

## Phase roadmap

| Phase | Adds |
| --- | --- |
| 1 | Foundation: Go API + React dashboard + health check. *(done)* |
| 2 | CSV telemetry upload and validation. *(done)* |
| 3 | Analyzer engine: health, risk, degradation, stress. *(done)* |
| 4 | Risk explanation engine: deterministic risk factors. *(done)* |
| 5 | LLM agent: plain-language report (OpenAI + mock fallback). *(done)* |
| 6 | Polished dashboard + Recharts visualizations. *(done)* |
| 7 | Follow-up Q&A (chat) grounded in the latest analysis. *(done)* |
| 8 | SQLite persistence for saved reports. *(done)* |
| 9 | Hardening: standardized errors, logging, more tests, DX. *(done)* |
| 10 | Portfolio polish: docs, demo, screenshots. *(done)* |
| 11 | Advanced: session comparison, PDF export, Docker Compose. *(done)* |
