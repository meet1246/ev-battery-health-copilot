// Package risk turns a BatteryAnalysis into human-readable risk factors using
// deterministic rules (no LLM). Thresholds mirror the scoring system so the
// explanations stay consistent with the health score.
package risk

import (
	"fmt"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
)

// Detection thresholds, kept together for easy auditing/tuning.
const (
	tempCriticalC = 55.0
	tempHighC     = 50.0
	tempWarnC     = 45.0
	avgTempHighC  = 40.0

	highTempEventsThreshold = 5

	fastChargeCritical = 20
	fastChargeHigh     = 10
	fastChargeMedium   = 5

	powerExtremeKW = 200.0
	powerHighKW    = 150.0

	socHighCritical = 60.0
	socHighHigh     = 40.0
	socHighMedium   = 20.0
	socLowHigh      = 25.0
	socLowMedium    = 10.0

	degradationHigh   = 20.0
	degradationMedium = 10.0

	healthyScoreThreshold = 90
)

// Evaluate inspects a BatteryAnalysis and returns the applicable risk factors.
// It is deterministic and returns an empty (non-nil) slice when nothing applies.
func Evaluate(a models.BatteryAnalysis) []models.RiskFactor {
	factors := []models.RiskFactor{}

	factors = appendThermalFactors(factors, a)
	factors = appendChargingFactors(factors, a)
	factors = appendSOCFactors(factors, a)
	factors = appendMileageFactors(factors, a)

	// Positive factor only when the battery is healthy and essentially no risks
	// were detected.
	if a.BatteryHealthScore >= healthyScoreThreshold && len(factors) == 0 {
		factors = append(factors, models.RiskFactor{
			Title:          "Healthy Battery Usage Pattern",
			Severity:       models.SeverityLow,
			Evidence:       "Battery health score is high and no major stress pattern was detected.",
			Recommendation: recHealthyContinue,
			Category:       models.CategoryGeneral,
		})
	}

	return factors
}

func appendThermalFactors(factors []models.RiskFactor, a models.BatteryAnalysis) []models.RiskFactor {
	switch {
	case a.MaxBatteryTemp > tempCriticalC:
		factors = append(factors, models.RiskFactor{
			Title:          "Critical Battery Temperature",
			Severity:       models.SeverityCritical,
			Evidence:       fmt.Sprintf("Battery reached %g°C, above the %g°C critical threshold.", a.MaxBatteryTemp, tempCriticalC),
			Recommendation: recAvoidHotFastCharge,
			Category:       models.CategoryThermal,
		})
	case a.MaxBatteryTemp > tempHighC:
		factors = append(factors, models.RiskFactor{
			Title:          "High Battery Temperature",
			Severity:       models.SeverityHigh,
			Evidence:       fmt.Sprintf("Battery reached %g°C, above the %g°C threshold.", a.MaxBatteryTemp, tempHighC),
			Recommendation: recAvoidHotFastCharge,
			Category:       models.CategoryThermal,
		})
	case a.MaxBatteryTemp > tempWarnC:
		factors = append(factors, models.RiskFactor{
			Title:          "Elevated Battery Temperature",
			Severity:       models.SeverityMedium,
			Evidence:       fmt.Sprintf("Battery reached %g°C, above the %g°C warning threshold.", a.MaxBatteryTemp, tempWarnC),
			Recommendation: recAvoidHotFastCharge,
			Category:       models.CategoryThermal,
		})
	}

	if a.AvgBatteryTemp > avgTempHighC {
		factors = append(factors, models.RiskFactor{
			Title:          "Sustained High Average Temperature",
			Severity:       models.SeverityHigh,
			Evidence:       fmt.Sprintf("Average battery temperature was %g°C, above %g°C.", a.AvgBatteryTemp, avgTempHighC),
			Recommendation: recSustainedHeat,
			Category:       models.CategoryThermal,
		})
	}

	if a.HighTempEvents > highTempEventsThreshold {
		factors = append(factors, models.RiskFactor{
			Title:          "Repeated High-Temperature Events",
			Severity:       models.SeverityMedium,
			Evidence:       fmt.Sprintf("Battery exceeded %g°C in %d records.", tempWarnC, a.HighTempEvents),
			Recommendation: recSustainedHeat,
			Category:       models.CategoryThermal,
		})
	}

	return factors
}

func appendChargingFactors(factors []models.RiskFactor, a models.BatteryAnalysis) []models.RiskFactor {
	switch {
	case a.FastChargingEvents > fastChargeCritical:
		factors = append(factors, models.RiskFactor{
			Title:          "Frequent DC Fast Charging",
			Severity:       models.SeverityCritical,
			Evidence:       fmt.Sprintf("The session contains %d DC fast charging records.", a.FastChargingEvents),
			Recommendation: recPreferLevel2,
			Category:       models.CategoryCharging,
		})
	case a.FastChargingEvents > fastChargeHigh:
		factors = append(factors, models.RiskFactor{
			Title:          "Frequent DC Fast Charging",
			Severity:       models.SeverityHigh,
			Evidence:       fmt.Sprintf("The session contains %d DC fast charging records.", a.FastChargingEvents),
			Recommendation: recPreferLevel2,
			Category:       models.CategoryCharging,
		})
	case a.FastChargingEvents > fastChargeMedium:
		factors = append(factors, models.RiskFactor{
			Title:          "Frequent DC Fast Charging",
			Severity:       models.SeverityMedium,
			Evidence:       fmt.Sprintf("The session contains %d DC fast charging records.", a.FastChargingEvents),
			Recommendation: recPreferLevel2,
			Category:       models.CategoryCharging,
		})
	}

	switch {
	case a.MaxChargingPower > powerExtremeKW:
		factors = append(factors, models.RiskFactor{
			Title:          "Extreme Charging Power",
			Severity:       models.SeverityHigh,
			Evidence:       fmt.Sprintf("Peak charging power reached %g kW, above %g kW.", a.MaxChargingPower, powerExtremeKW),
			Recommendation: recModeratePower,
			Category:       models.CategoryCharging,
		})
	case a.MaxChargingPower > powerHighKW:
		factors = append(factors, models.RiskFactor{
			Title:          "High Charging Power",
			Severity:       models.SeverityMedium,
			Evidence:       fmt.Sprintf("Peak charging power reached %g kW, above %g kW.", a.MaxChargingPower, powerHighKW),
			Recommendation: recModeratePower,
			Category:       models.CategoryCharging,
		})
	}

	return factors
}

func appendSOCFactors(factors []models.RiskFactor, a models.BatteryAnalysis) []models.RiskFactor {
	switch {
	case a.TimeAbove80Percent > socHighCritical:
		factors = append(factors, models.RiskFactor{
			Title:          "Extended Time Above 80% SOC",
			Severity:       models.SeverityCritical,
			Evidence:       fmt.Sprintf("Battery was above 80%% SOC for %g%% of the analyzed records.", a.TimeAbove80Percent),
			Recommendation: recKeep20to80,
			Category:       models.CategoryStateOfCharge,
		})
	case a.TimeAbove80Percent > socHighHigh:
		factors = append(factors, models.RiskFactor{
			Title:          "Extended Time Above 80% SOC",
			Severity:       models.SeverityHigh,
			Evidence:       fmt.Sprintf("Battery was above 80%% SOC for %g%% of the analyzed records.", a.TimeAbove80Percent),
			Recommendation: recKeep20to80,
			Category:       models.CategoryStateOfCharge,
		})
	case a.TimeAbove80Percent > socHighMedium:
		factors = append(factors, models.RiskFactor{
			Title:          "Extended Time Above 80% SOC",
			Severity:       models.SeverityMedium,
			Evidence:       fmt.Sprintf("Battery was above 80%% SOC for %g%% of the analyzed records.", a.TimeAbove80Percent),
			Recommendation: recKeep20to80,
			Category:       models.CategoryStateOfCharge,
		})
	}

	switch {
	case a.TimeBelow10Percent > socLowHigh:
		factors = append(factors, models.RiskFactor{
			Title:          "Extended Time Below 10% SOC",
			Severity:       models.SeverityHigh,
			Evidence:       fmt.Sprintf("Battery was below 10%% SOC for %g%% of the analyzed records.", a.TimeBelow10Percent),
			Recommendation: recAvoidDeepDischarge,
			Category:       models.CategoryStateOfCharge,
		})
	case a.TimeBelow10Percent > socLowMedium:
		factors = append(factors, models.RiskFactor{
			Title:          "Extended Time Below 10% SOC",
			Severity:       models.SeverityMedium,
			Evidence:       fmt.Sprintf("Battery was below 10%% SOC for %g%% of the analyzed records.", a.TimeBelow10Percent),
			Recommendation: recAvoidDeepDischarge,
			Category:       models.CategoryStateOfCharge,
		})
	}

	return factors
}

func appendMileageFactors(factors []models.RiskFactor, a models.BatteryAnalysis) []models.RiskFactor {
	switch {
	case a.EstimatedDegradationPercent > degradationHigh:
		factors = append(factors, models.RiskFactor{
			Title:          "Significant Estimated Degradation",
			Severity:       models.SeverityHigh,
			Evidence:       fmt.Sprintf("Estimated capacity degradation is %g%% based on mileage and stress (educational estimate).", a.EstimatedDegradationPercent),
			Recommendation: recMileageAging,
			Category:       models.CategoryMileage,
		})
	case a.EstimatedDegradationPercent > degradationMedium:
		factors = append(factors, models.RiskFactor{
			Title:          "Noticeable Estimated Degradation",
			Severity:       models.SeverityMedium,
			Evidence:       fmt.Sprintf("Estimated capacity degradation is %g%% based on mileage and stress (educational estimate).", a.EstimatedDegradationPercent),
			Recommendation: recMileageAging,
			Category:       models.CategoryMileage,
		})
	}

	return factors
}
