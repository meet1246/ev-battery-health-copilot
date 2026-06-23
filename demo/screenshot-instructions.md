# Screenshot Capture Instructions

Exact steps to produce the portfolio screenshots in `demo/screenshots/`.
(These were not auto-captured in the build environment — capture them manually.)

## Setup

1. Start the backend: `cd backend && go run ./cmd/server`
2. Start the frontend: `cd frontend && npm run dev`
3. Open **http://localhost:5173** in a desktop browser, window ~1280 px wide.
   The status badge should read **Backend connected**.

---

## 1. `dashboard-analysis.png` — Dashboard after analysis

- Drag **`backend/data/sample_ev_data.csv`** onto the upload card (or click *browse*).
- Click **Analyze Battery Data** and wait for results.
- Scroll to the **top** so the header ("Backend connected"), the **Score summary**
  (Battery Health Score **85 / Good**, Medium/degradation, Max Temp), and the
  **metric grid** are visible.
- Capture the viewport → save as `dashboard-analysis.png`.

## 2. `dashboard-charts.png` — Telemetry charts

- With the analysis on screen, scroll to the **Charts** section.
- Confirm all four charts render: *SOC over time*, *Battery temperature over time*,
  *Charging power over time*, and *Stress score breakdown* (bar chart).
- Capture → `dashboard-charts.png`.

## 3. `risk-and-ai.png` *(optional)* — Risk factors + AI report

- Scroll to the **Risk factors** cards and the **AI Copilot Report** card (note the
  **Mock agent** badge when no OpenAI key is set).
- Capture both → `risk-and-ai.png`.

## 4. `agent-chat.png` — Ask-the-Agent

- Scroll to **Ask the Agent**.
- Click an example chip, e.g. **"What should I change first?"**.
- Wait for the answer bubble (with the source badge) to appear.
- Capture the conversation → `agent-chat.png`.

## 5. `saved-reports.png` — Saved Reports

- Back on the dashboard, in the **Save** card enter a name (e.g. *"June Fast
  Charging Session"*) and click **Save Report** (confirm the success message).
- Click **Saved reports →** (top-right), then click the report row to open its
  detail (score summary, metrics, risk factors, AI report).
- Capture the list + detail → `saved-reports.png`.

## 6. `session-comparison.png` — Compare two sessions

- Click **Compare →** (top-right).
- **Session A:** choose `backend/data/sample_ev_data.csv`.
- **Session B:** choose a second CSV — copy the sample and raise temps / add
  `DC_FAST` rows so the diff is visible (or reuse the stressed sample from the demo).
- Click **Compare Sessions** and capture the diff table (green = B better, red =
  worse) → `session-comparison.png`.

## 7. `pdf-report-preview.png` — PDF export *(if possible)*

- After any analysis, click **⬇ Download PDF**.
- Open the downloaded `battery-report-analysis.pdf` in a PDF viewer.
- Capture the first page → `pdf-report-preview.png`.
