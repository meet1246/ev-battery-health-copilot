# API Reference

Base URL: `http://localhost:8080`

All endpoints are under `/api`. Requests and responses are JSON unless noted
(upload/analyze accept `multipart/form-data`).

### Standardized error envelope

Every failure returns the same shape:

```json
{ "success": false, "error": "Human-readable message", "details": [] }
```

`details` is always an array (often empty; for invalid CSVs it lists the
specific problems). Row-level CSV validation uses a richer shape (see
`/api/upload`).

---

## GET /api/health

**Purpose:** liveness/readiness probe and the frontend's connection check.

**Request:** none.

**Response — 200:**
```json
{ "status": "ok", "service": "EV Battery Health Copilot API", "version": "0.1.0" }
```

---

## POST /api/upload

**Purpose:** validate and parse a telemetry CSV (no analysis).

**Request:** `multipart/form-data` with a `file` field (a `.csv`, max 5 MB).

```bash
curl -F "file=@backend/data/sample_ev_data.csv" http://localhost:8080/api/upload
```

**Response — 200 (valid):**
```json
{ "success": true, "record_count": 126, "records": [ /* TelemetryRecord[] */ ], "validation_errors": [] }
```

**Response — 200 (row validation failed):**
```json
{
  "success": false,
  "record_count": 0,
  "records": [],
  "validation_errors": [ { "row": 4, "field": "soc", "message": "SOC must be between 0 and 100" } ]
}
```

**Error — 400 / 413:** standardized envelope (empty file, wrong/missing headers, file too large).

---

## POST /api/analyze

**Purpose:** parse + analyze telemetry, then attach risk factors and an AI report.
Also stores the result as the **latest analysis** (used by `/api/ask` and `/api/reports`).

**Request:** either `multipart/form-data` with a `file` field (preferred), **or**
`application/json` with `{ "records": TelemetryRecord[] }`.

```bash
curl -F "file=@backend/data/sample_ev_data.csv" http://localhost:8080/api/analyze
```

**Response — 200:**
```json
{
  "success": true,
  "records": [ /* TelemetryRecord[] */ ],
  "analysis": {
    "record_count": 126, "avg_battery_temp": 32.4, "max_battery_temp": 43.9, "min_battery_temp": 21.6,
    "avg_soc": 57, "max_soc": 76, "min_soc": 31.8,
    "fast_charging_events": 16, "high_temp_events": 0, "low_soc_events": 0,
    "time_above_80_percent": 0, "time_below_10_percent": 0,
    "avg_charging_power": 28, "max_charging_power": 124,
    "thermal_stress_score": 26, "charging_stress_score": 27, "soc_stress_score": 0,
    "estimated_degradation_percent": 1.9, "battery_health_score": 85, "risk_level": "Good"
  },
  "risk_factors": [
    { "title": "Frequent DC Fast Charging", "severity": "High",
      "evidence": "The session contains 16 DC fast charging records.",
      "recommendation": "Use Level 2 charging for daily charging when possible and reserve DC fast charging for long trips.",
      "category": "Charging" }
  ],
  "agent_report": {
    "summary": "...", "main_causes": ["..."], "recommendations": ["..."],
    "maintenance_note": "...", "educational_disclaimer": "..."
  },
  "agent_source": "mock"
}
```

`agent_source` is `"openai"` when a key is set, otherwise `"mock"`.

**Error:** row validation → the `/api/upload` validation shape; structural/JSON errors → standardized envelope (400).

---

## POST /api/compare

**Purpose:** analyze two telemetry CSVs and return both for a side-by-side
comparison. Deterministic (no LLM); does **not** affect the latest-analysis
context used by chat/reports.

**Request:** `multipart/form-data` with `file_a` and `file_b` (both `.csv`, max 5 MB).

```bash
curl -F "file_a=@session1.csv" -F "file_b=@session2.csv" http://localhost:8080/api/compare
```

**Response — 200:**
```json
{
  "success": true,
  "a": { "analysis": { /* BatteryAnalysis */ }, "risk_factors": [ /* RiskFactor[] */ ] },
  "b": { "analysis": { /* BatteryAnalysis */ }, "risk_factors": [ /* RiskFactor[] */ ] }
}
```

**Error:** a missing / invalid / oversized file, or one that fails validation →
standardized envelope (400), naming the offending field (`file_a` / `file_b`).

---

## POST /api/ask

**Purpose:** answer a follow-up question grounded in the latest analysis. Requires a
prior successful `/api/analyze` in the session.

**Request — `application/json`:**
```json
{ "question": "What is the biggest risk factor?" }
```

**Response — 200:**
```json
{ "success": true, "answer": "The most significant factor is ...", "agent_source": "mock" }
```

**Errors (standardized envelope):**
- Empty question → 400 `"Question cannot be empty."`
- Over 500 chars → 400 `"Question must be 500 characters or fewer."`
- No analysis yet → 200 `"No battery analysis available. Upload and analyze a CSV file before asking questions."`

---

## POST /api/reports

**Purpose:** save the latest analysis as a named report.

**Request — `application/json`:**
```json
{ "session_name": "June Fast Charging Session" }
```

**Response — 200:**
```json
{ "success": true, "report_id": 1 }
```

**Error — 200/503:** no latest analysis → `"No analysis available to save."`; storage down → `"Report storage is unavailable."`

---

## GET /api/reports

**Purpose:** list saved report summaries (newest first).

**Response — 200:**
```json
{
  "success": true,
  "reports": [
    { "id": 1, "session_name": "June Fast Charging Session", "created_at": "2026-06-22T10:00:00Z",
      "record_count": 126, "battery_health_score": 85, "risk_level": "Good", "estimated_degradation_percent": 1.9 }
  ]
}
```

---

## GET /api/reports/:id

**Purpose:** fetch a full saved report (including `analysis`, `risk_factors`, `agent_report`).

**Response — 200:**
```json
{ "success": true, "report": { /* SavedReport: summary fields + analysis + risk_factors + agent_report */ } }
```

**Error:** invalid id → 400; not found → 404 `"Report not found."` (standardized envelope).

---

## DELETE /api/reports/:id

**Purpose:** delete a saved report.

**Response — 200:**
```json
{ "success": true }
```

**Error:** invalid id → 400; not found → 404 `"Report not found."` (standardized envelope).
