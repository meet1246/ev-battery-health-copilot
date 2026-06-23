# Sample Report — "June Fast Charging Session"

> An example of the analysis EV Battery Health Copilot produces from an uploaded
> telemetry CSV. Numbers are illustrative (synthetic data).
> **Educational analysis — not a manufacturer-certified diagnosis.**

| | |
| --- | --- |
| **Session name** | June Fast Charging Session |
| **Created** | 2026-06-22 10:14 |
| **Records** | 100 |
| **Battery Health Score** | **70 / 100** |
| **Risk Level** | 🟠 Medium Risk |
| **Estimated Degradation** | 6.5% *(educational estimate)* |

## Key metrics

| Metric | Value |
| --- | --- |
| Avg battery temp | 33.5 °C |
| Max battery temp | 48.0 °C |
| Average SOC | 64% |
| Fast-charging events | 12 |
| High-temperature events | 5 |
| Time above 80% SOC | 25% |
| Max charging power | 145 kW |
| Stress (thermal / charging / SOC) | 55 / 52 / 25 |

## Risk factors

| Factor | Severity | Evidence |
| --- | --- | --- |
| Elevated Battery Temperature | Medium | Battery reached 48 °C, above the 45 °C warning threshold. |
| Repeated High-Temperature Events | Medium | Battery exceeded 45 °C in 5 records. |
| Frequent DC Fast Charging | High | The session contains 12 DC fast charging records. |
| Extended Time Above 80% SOC | Medium | Battery was above 80% SOC for 25% of the analyzed records. |

## AI Copilot report

**Summary** — Across 100 telemetry records, the estimated battery health score is
70 out of 100, placing it in the "Medium Risk" band. Four usage patterns
contributed to the score, with thermal/charging/SOC stress of 55/52/25.

**Main causes**
- Elevated Battery Temperature (Medium): Battery reached 48 °C, above the 45 °C warning threshold.
- Frequent DC Fast Charging (High): The session contains 12 DC fast charging records.
- Extended Time Above 80% SOC (Medium): Battery was above 80% SOC for 25% of the analyzed records.

**Recommendations**
- Avoid repeated fast charging when the battery is already hot; allow it to cool between high-power sessions.
- Use Level 2 charging for daily charging and reserve DC fast charging for long trips.
- For daily use, keep charge closer to 20–80% unless extra range is needed.

**Maintenance note** — Review charging and thermal habits; consider a routine
battery check if the pattern continues.

**Disclaimer** — This is an educational analysis generated from the provided
telemetry. It is not a manufacturer-certified diagnosis or professional repair
advice.
