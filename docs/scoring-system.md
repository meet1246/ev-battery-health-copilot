# Battery Health Scoring System

> ⚠️ **Educational disclaimer.** This scoring model is a transparent, rule-based
> heuristic built for demonstration and learning. It is **not** a
> manufacturer-certified measurement of battery state-of-health, and it must not
> be used for warranty, safety, resale, or engineering decisions. Real
> state-of-health estimation requires cell-level data, manufacturer models, and
> calibrated instrumentation.

All thresholds and weights below live in one place in the code:
[`backend/internal/analyzer/scoring.go`](../backend/internal/analyzer/scoring.go).
The engine is deterministic and divides safely (empty input is rejected).

---

## 1. What the battery health score means

The **Battery Health Score** is an integer from **0 to 100**. It starts at 100
("as-new") and subtracts penalties for stressful usage patterns detected in the
telemetry (high temperatures, frequent DC fast charging, time spent at very high
or very low SOC, high peak power, and accumulated mileage). A higher score means
less observed stress; a lower score means more.

The score is then mapped to a categorical **Risk Level**.

## 2. Stress score definitions

Three independent stress scores summarize *where* the stress comes from. Each is
**0 (no stress) to 100 (severe stress)**, with internal weights that sum to 100.

| Stress score | Driven by | Components (weight) |
| --- | --- | --- |
| **Thermal** | Heat exposure | avg battery temp 25→45 °C (50) · max temp 40→55 °C (30) · share of samples >45 °C (20) |
| **Charging** | Fast-charging habits | share of samples DC-fast charging, full at ≥50% (50) · max power 50→250 kW (30) · avg charging power 7→150 kW (20) |
| **SOC** | State-of-charge habits | time above 80% SOC, full at ≥60% (60) · time below 10% SOC, full at ≥25% (40) |

"Time above/below" is approximated as the **proportion of records** meeting the
condition (assumes roughly uniform sampling).

## 3. Risk level bands

| Health score | Risk level |
| --- | --- |
| 90 – 100 | **Excellent** |
| 75 – 89 | **Good** |
| 60 – 74 | **Medium Risk** |
| 40 – 59 | **High Risk** |
| 0 – 39 | **Critical** |

## 4. Penalty table (health score)

Penalties are **tiered**: within each category only the single most severe
matching tier applies (they are not stacked). The final score is clamped to
[0, 100].

| Category | Condition | Penalty |
| --- | --- | --- |
| Max battery temp | > 55 °C | −25 |
| | > 50 °C | −18 |
| | > 45 °C | −10 |
| Avg battery temp | > 40 °C | −12 |
| | > 35 °C | −8 |
| DC fast charging events | > 20 | −16 |
| | > 10 | −10 |
| | > 5 | −5 |
| Time above 80% SOC | > 60% of records | −15 |
| | > 40% of records | −10 |
| | > 20% of records | −5 |
| Time below 10% SOC | > 25% of records | −10 |
| | > 10% of records | −5 |
| Max charging power | > 200 kW | −15 |
| | > 150 kW | −10 |
| | > 100 kW | −5 |
| Mileage | > 250,000 km | −15 |
| | > 150,000 km | −10 |
| | > 80,000 km | −5 |

## 5. Estimated degradation (educational)

A simple, clearly-labelled capacity-fade estimate:

```
EstimatedDegradationPercent =
      (mileage_km / 100,000) × 4.0          // base mileage fade
    + (avg(thermal, charging, soc) / 100) × 8.0   // stress adjustment
```

- **Base mileage fade:** ~4% per 100,000 km (a rough, illustrative figure).
- **Stress adjustment:** up to +8% when all three stress scores are maxed.
- Result is clamped to [0, 100] and rounded to one decimal.

Again: this is an **educational heuristic**, not a certified measurement.

## 6. Worked example (bundled sample data)

`sample_ev_data.csv` (126 rows) analyzes to roughly: max temp ≈ 43.9 °C,
16 fast-charging samples, max power ≈ 124 kW, SOC never above 80% or below 10%.
Penalties: fast-charging > 10 (−10) and max power > 100 kW (−5) ⇒ **health 85 →
"Good"**, with low thermal/charging stress and zero SOC stress.

The same thresholds drive the **risk engine** (`internal/risk`), so the AI report
and risk factors stay consistent with the score.

## See also

- [`architecture.md`](architecture.md) — how the analyzer and risk engine fit together.
- [`api.md`](api.md) — the `/api/analyze` response that carries these numbers.
- [`../demo/sample_report.md`](../demo/sample_report.md) — a worked example report.

