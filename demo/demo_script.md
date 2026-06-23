# Demo Script (≈ 2 minutes)

A tight, narrated walkthrough for a portfolio video or live demo. Have the backend
and frontend running (`go run ./cmd/server` and `npm run dev`), then open
**http://localhost:5173**.

> Each block is **[say]** narration and **(do)** the action.

---

### 1. Introduction — 15s

**[say]** "This is EV Battery Health Copilot — a full-stack AI agent that analyzes
electric-vehicle battery telemetry. A Go backend computes battery health,
degradation risk, and thermal/charging/SOC stress, and an LLM agent explains the
results. It uses synthetic sample data and is educational, not a certified
diagnosis."

### 2. Upload telemetry — 10s

**(do)** Drag `backend/data/sample_ev_data.csv` onto the upload card.
**[say]** "I upload a day of battery telemetry as CSV — the backend validates the
schema and every row before anything else."

### 3. Run analysis — 10s

**(do)** Click **Analyze Battery Data**.
**[say]** "One request parses, validates, scores, builds risk factors, and
generates the AI report."

### 4. Score and risk factors — 20s

**[say]** "The battery health score is **85 out of 100 — 'Good'**. Crucially, the
**Go engine** computes that score deterministically; the LLM never calculates it.
The risk engine explains *why*: here, frequent DC fast charging, with the exact
evidence and a recommendation."

### 5. Charts — 15s

**(do)** Scroll to the charts.
**[say]** "Recharts visualizes SOC, temperature, and charging power over time, plus
a stress-score breakdown — so the numbers are easy to read."

### 6. Ask the agent — 20s

**(do)** Click the chip **"What should I change first?"**.
**[say]** "I can ask follow-up questions. The answer is grounded strictly in the
computed analysis — it won't invent numbers. With no API key it uses a
deterministic mock, so it always works offline; set an OpenAI key to use the LLM."

### 7. Save a report — 10s

**(do)** Enter a session name, click **Save Report**.
**[say]** "Analyses persist to SQLite and appear on the Saved Reports page, where I
can reopen or delete them."

### 8. Compare two sessions — 15s

**(do)** Click **Compare →**, choose two CSVs, click **Compare Sessions**.
**[say]** "I can compare two sessions side by side — health, degradation, charging,
and temperature — with green/red deltas to see whether the battery is improving or
degrading between trips."

### 9. Export the PDF — 10s

**(do)** Back on the dashboard, click **⬇ Download PDF**.
**[say]** "And export a shareable PDF report — score, metrics, risk factors, and the
AI write-up — generated client-side."

### 10. Close — 15s

**[say]** "Under the hood: **Go + Gin**, a pure-Go analysis and risk engine, an LLM
agent with a deterministic mock fallback, **SQLite** persistence, and a **React +
TypeScript + Tailwind + Recharts** frontend — hardened with a standardized error
contract, structured logging, **51 automated tests**, and Docker Compose. It's a
clean demonstration of explainable AI over automotive telemetry: deterministic,
testable scoring, with the LLM doing only what LLMs are good at — explaining."
