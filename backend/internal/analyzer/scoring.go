package analyzer

import (
	"math"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
)

// ============================================================================
// Scoring constants — single source of truth for the analysis engine.
// All thresholds and weights live here so the model is easy to audit/tune.
// ============================================================================

const (
	// Event detection thresholds.
	highTempThresholdC  = 45.0 // battery temp (°C) considered "high"
	lowSOCThresholdPct  = 10.0 // SOC (%) considered "low"
	highSOCThresholdPct = 80.0 // SOC (%) considered "high"

	// Educational degradation model (NOT manufacturer-certified).
	mileageDegradationPer100kKm = 4.0 // % capacity fade per 100,000 km
	maxStressDegradationBonus   = 8.0 // extra % at maximum combined stress
)

// scaleLinear maps x within [lo, hi] to [0, 1], clamped at both ends.
func scaleLinear(x, lo, hi float64) float64 {
	if hi <= lo {
		return 0
	}
	return clamp01((x - lo) / (hi - lo))
}

func clamp01(x float64) float64 {
	switch {
	case x < 0:
		return 0
	case x > 1:
		return 1
	default:
		return x
	}
}

// clampScore clamps to [0, 100] and rounds to the nearest integer.
func clampScore(x float64) int {
	switch {
	case x < 0:
		return 0
	case x > 100:
		return 100
	default:
		return int(math.Round(x))
	}
}

// ratio returns count/total, guarding against division by zero.
func ratio(count, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(count) / float64(total)
}

// ----------------------------------------------------------------------------
// Stress scores: each 0 (no stress) .. 100 (severe stress). Weights within each
// score sum to 100 at maximum.
// ----------------------------------------------------------------------------

// thermalStressScore reflects high temperatures and average battery temp.
func thermalStressScore(avgTemp, maxTemp float64, highTempEvents, recordCount int) int {
	score := scaleLinear(avgTemp, 25, 45) * 50  // sustained heat
	score += scaleLinear(maxTemp, 40, 55) * 30  // peak heat
	score += ratio(highTempEvents, recordCount) * 20 // frequency of hot samples
	return clampScore(score)
}

// chargingStressScore reflects DC fast-charging frequency and high power.
func chargingStressScore(fastChargingEvents, recordCount int, avgChargingPower, maxChargingPower float64) int {
	score := clamp01(ratio(fastChargingEvents, recordCount)/0.5) * 50 // 50%+ samples fast → full
	score += scaleLinear(maxChargingPower, 50, 250) * 30              // peak power
	score += scaleLinear(avgChargingPower, 7, 150) * 20              // average power while charging
	return clampScore(score)
}

// socStressScore reflects time spent at high (>80%) and low (<10%) SOC.
func socStressScore(timeAbove80, timeBelow10 float64) int {
	score := clamp01((timeAbove80/100)/0.6) * 60 // 60%+ time high → full
	score += clamp01((timeBelow10/100)/0.25) * 40 // 25%+ time low → full
	return clampScore(score)
}

// ----------------------------------------------------------------------------
// Battery health score: start at 100 and subtract tiered penalties (the most
// severe matching tier in each category applies — penalties are not stacked
// within a category). Final score is clamped to [0, 100].
// ----------------------------------------------------------------------------

func batteryHealthScore(a models.BatteryAnalysis, maxMileage float64) int {
	score := 100.0

	switch { // 1. Max battery temp
	case a.MaxBatteryTemp > 55:
		score -= 25
	case a.MaxBatteryTemp > 50:
		score -= 18
	case a.MaxBatteryTemp > 45:
		score -= 10
	}

	switch { // 2. Average battery temp
	case a.AvgBatteryTemp > 40:
		score -= 12
	case a.AvgBatteryTemp > 35:
		score -= 8
	}

	switch { // 3. DC fast charging events
	case a.FastChargingEvents > 20:
		score -= 16
	case a.FastChargingEvents > 10:
		score -= 10
	case a.FastChargingEvents > 5:
		score -= 5
	}

	switch { // 4. Time above 80% SOC
	case a.TimeAbove80Percent > 60:
		score -= 15
	case a.TimeAbove80Percent > 40:
		score -= 10
	case a.TimeAbove80Percent > 20:
		score -= 5
	}

	switch { // 5. Time below 10% SOC
	case a.TimeBelow10Percent > 25:
		score -= 10
	case a.TimeBelow10Percent > 10:
		score -= 5
	}

	switch { // 6. Max charging power
	case a.MaxChargingPower > 200:
		score -= 15
	case a.MaxChargingPower > 150:
		score -= 10
	case a.MaxChargingPower > 100:
		score -= 5
	}

	switch { // 7. Mileage (km)
	case maxMileage > 250000:
		score -= 15
	case maxMileage > 150000:
		score -= 10
	case maxMileage > 80000:
		score -= 5
	}

	return clampScore(score)
}

// estimatedDegradation is an EDUCATIONAL capacity-fade estimate (not certified):
// base mileage fade plus an adjustment driven by combined stress.
func estimatedDegradation(maxMileage float64, thermal, charging, soc int) float64 {
	base := (maxMileage / 100000) * mileageDegradationPer100kKm
	stressAvg := float64(thermal+charging+soc) / 3.0
	stressAdj := (stressAvg / 100) * maxStressDegradationBonus

	deg := base + stressAdj
	switch {
	case deg < 0:
		deg = 0
	case deg > 100:
		deg = 100
	}
	return math.Round(deg*10) / 10
}

// riskLevel maps a health score to a categorical band.
func riskLevel(score int) string {
	switch {
	case score >= 90:
		return "Excellent"
	case score >= 75:
		return "Good"
	case score >= 60:
		return "Medium Risk"
	case score >= 40:
		return "High Risk"
	default:
		return "Critical"
	}
}
