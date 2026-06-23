// Package analyzer turns parsed EV telemetry into aggregate metrics, stress
// scores, an educational degradation estimate, a battery health score, and a
// risk level. It is deterministic and never divides by zero.
package analyzer

import (
	"errors"
	"math"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
)

// ErrNoRecords is returned when analysis is requested with no telemetry.
var ErrNoRecords = errors.New("no telemetry records to analyze")

// Analyze computes a full BatteryAnalysis from parsed telemetry. It returns
// ErrNoRecords for empty input.
func Analyze(records []models.TelemetryRecord) (models.BatteryAnalysis, error) {
	if len(records) == 0 {
		return models.BatteryAnalysis{}, ErrNoRecords
	}

	n := len(records)

	first := records[0]
	var (
		sumTemp, sumSOC  float64
		maxTemp, minTemp = first.BatteryTemp, first.BatteryTemp
		maxSOC, minSOC   = first.SOC, first.SOC
		maxMileage       = first.Mileage

		fastChargingEvents, highTempEvents, lowSOCEvents int
		above80Count, below10Count                       int

		sumChargingPower float64
		chargingSamples  int
		maxChargingPower float64
	)

	for _, r := range records {
		sumTemp += r.BatteryTemp
		sumSOC += r.SOC

		if r.BatteryTemp > maxTemp {
			maxTemp = r.BatteryTemp
		}
		if r.BatteryTemp < minTemp {
			minTemp = r.BatteryTemp
		}
		if r.SOC > maxSOC {
			maxSOC = r.SOC
		}
		if r.SOC < minSOC {
			minSOC = r.SOC
		}
		if r.Mileage > maxMileage {
			maxMileage = r.Mileage
		}

		if r.ChargerType == models.ChargerDCFast && r.ChargingPower > 0 {
			fastChargingEvents++
		}
		if r.BatteryTemp > highTempThresholdC {
			highTempEvents++
		}
		if r.SOC < lowSOCThresholdPct {
			lowSOCEvents++
			below10Count++
		}
		if r.SOC > highSOCThresholdPct {
			above80Count++
		}
		if r.ChargingPower > 0 {
			sumChargingPower += r.ChargingPower
			chargingSamples++
		}
		if r.ChargingPower > maxChargingPower {
			maxChargingPower = r.ChargingPower
		}
	}

	avgTemp := sumTemp / float64(n)
	avgSOC := sumSOC / float64(n)
	timeAbove80 := ratio(above80Count, n) * 100
	timeBelow10 := ratio(below10Count, n) * 100

	avgChargingPower := 0.0
	if chargingSamples > 0 {
		avgChargingPower = sumChargingPower / float64(chargingSamples)
	}

	analysis := models.BatteryAnalysis{
		RecordCount:        n,
		AvgBatteryTemp:     round1(avgTemp),
		MaxBatteryTemp:     round1(maxTemp),
		MinBatteryTemp:     round1(minTemp),
		AvgSOC:             round1(avgSOC),
		MaxSOC:             round1(maxSOC),
		MinSOC:             round1(minSOC),
		FastChargingEvents: fastChargingEvents,
		HighTempEvents:     highTempEvents,
		LowSOCEvents:       lowSOCEvents,
		TimeAbove80Percent: round1(timeAbove80),
		TimeBelow10Percent: round1(timeBelow10),
		AvgChargingPower:   round1(avgChargingPower),
		MaxChargingPower:   round1(maxChargingPower),
	}

	// Stress scores (0..100). Computed from raw (unrounded) aggregates.
	analysis.ThermalStressScore = thermalStressScore(avgTemp, maxTemp, highTempEvents, n)
	analysis.ChargingStressScore = chargingStressScore(fastChargingEvents, n, avgChargingPower, maxChargingPower)
	analysis.SOCStressScore = socStressScore(timeAbove80, timeBelow10)

	// Health score, degradation, and risk band.
	analysis.BatteryHealthScore = batteryHealthScore(analysis, maxMileage)
	analysis.EstimatedDegradationPercent = estimatedDegradation(
		maxMileage,
		analysis.ThermalStressScore,
		analysis.ChargingStressScore,
		analysis.SOCStressScore,
	)
	analysis.RiskLevel = riskLevel(analysis.BatteryHealthScore)

	return analysis, nil
}

// round1 rounds to one decimal place.
func round1(x float64) float64 {
	return math.Round(x*10) / 10
}
