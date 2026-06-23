# Portfolio Assets Checklist

Assets to capture for the GitHub README / portfolio. Run the app first (see
[`demo_script.md`](demo_script.md)) and follow
[`screenshot-instructions.md`](screenshot-instructions.md).

## Screenshot targets

| # | Target | Filename | What should be visible |
| - | --- | --- | --- |
| 1 | Main dashboard after a successful analysis | `dashboard-analysis.png` | Header + "Backend connected", score summary (85 / Good), metric grid |
| 2 | Battery score cards and telemetry charts | `dashboard-charts.png` | The 4 Recharts: SOC, temperature, charging power, stress breakdown |
| 3 | Risk factors and AI report section | `risk-and-ai.png` *(optional)* | Risk-factor cards + AI Copilot report card |
| 4 | Ask-the-Agent conversation | `agent-chat.png` | A question + the agent's answer with the source badge |
| 5 | Saved Reports page | `saved-reports.png` | The reports list and an opened report detail |
| 6 | Session Comparison page | `session-comparison.png` | Two sessions + the diff table with deltas |
| 7 | Downloaded PDF report preview *(if possible)* | `pdf-report-preview.png` | The generated PDF opened in a viewer |

Save captured PNGs in [`demo/screenshots/`](screenshots/).

## Status

- [ ] `dashboard-analysis.png`
- [ ] `dashboard-charts.png`
- [ ] `agent-chat.png`
- [ ] `saved-reports.png`
- [ ] `session-comparison.png`
- [ ] `pdf-report-preview.png`

> **Note:** screenshots were **not** captured automatically in the build
> environment — the headless preview's screenshot pipeline was unavailable. The
> UI was verified by driving the running app and inspecting the DOM (dashboard,
> analysis, charts ×4, AI report, risk factors, chat answer, reports page, and
> comparison page all confirmed). Capture the images manually with
> [`screenshot-instructions.md`](screenshot-instructions.md).
