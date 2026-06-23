package tests

import (
	"testing"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/risk"
)

func hasCategory(factors []models.RiskFactor, category string) bool {
	for _, f := range factors {
		if f.Category == category {
			return true
		}
	}
	return false
}

func hasTitle(factors []models.RiskFactor, title string) bool {
	for _, f := range factors {
		if f.Title == title {
			return true
		}
	}
	return false
}

func TestHighMaxTemperatureProducesThermalFactor(t *testing.T) {
	factors := risk.Evaluate(models.BatteryAnalysis{MaxBatteryTemp: 58})
	if !hasCategory(factors, models.CategoryThermal) {
		t.Fatalf("expected a Thermal risk factor, got %+v", factors)
	}
}

func TestFrequentFastChargingProducesChargingFactor(t *testing.T) {
	factors := risk.Evaluate(models.BatteryAnalysis{FastChargingEvents: 25})
	if !hasCategory(factors, models.CategoryCharging) {
		t.Fatalf("expected a Charging risk factor, got %+v", factors)
	}
	if !hasTitle(factors, "Frequent DC Fast Charging") {
		t.Errorf("expected 'Frequent DC Fast Charging', got %+v", factors)
	}
}

func TestHighSOCTimeProducesSOCFactor(t *testing.T) {
	factors := risk.Evaluate(models.BatteryAnalysis{TimeAbove80Percent: 31})
	if !hasCategory(factors, models.CategoryStateOfCharge) {
		t.Fatalf("expected a State of Charge risk factor, got %+v", factors)
	}
}

func TestVeryHealthyAnalysisProducesPositiveFactor(t *testing.T) {
	factors := risk.Evaluate(models.BatteryAnalysis{BatteryHealthScore: 95})
	if len(factors) != 1 {
		t.Fatalf("expected exactly 1 (positive) factor, got %d: %+v", len(factors), factors)
	}
	if factors[0].Title != "Healthy Battery Usage Pattern" {
		t.Errorf("expected the positive factor, got %q", factors[0].Title)
	}
	if factors[0].Severity != models.SeverityLow {
		t.Errorf("expected Low severity, got %q", factors[0].Severity)
	}
}

func TestRiskFactorsHaveAllFields(t *testing.T) {
	// An analysis that triggers several factors.
	factors := risk.Evaluate(models.BatteryAnalysis{
		MaxBatteryTemp:     58,
		FastChargingEvents: 25,
		TimeAbove80Percent: 70,
	})
	if len(factors) == 0 {
		t.Fatal("expected at least one risk factor")
	}
	for i, f := range factors {
		if f.Title == "" || f.Severity == "" || f.Evidence == "" || f.Recommendation == "" || f.Category == "" {
			t.Errorf("factor %d is missing a field: %+v", i, f)
		}
	}
}

func TestRiskEngineHasNoDuplicateFactors(t *testing.T) {
	// Trigger as many rules as possible at once.
	factors := risk.Evaluate(models.BatteryAnalysis{
		MaxBatteryTemp:              58,
		AvgBatteryTemp:              42,
		HighTempEvents:              10,
		FastChargingEvents:          25,
		MaxChargingPower:            220,
		TimeAbove80Percent:          70,
		TimeBelow10Percent:          30,
		EstimatedDegradationPercent: 30,
		BatteryHealthScore:          15,
	})
	seen := make(map[string]bool)
	for _, f := range factors {
		if seen[f.Title] {
			t.Errorf("duplicate risk factor title: %q", f.Title)
		}
		seen[f.Title] = true
	}
	if len(factors) < 5 {
		t.Errorf("expected several factors for a heavily stressed dataset, got %d", len(factors))
	}
}

func TestEmptyOrNeutralAnalysisDoesNotCrash(t *testing.T) {
	// Zero-value analysis: must not panic and must return a non-nil slice.
	factors := risk.Evaluate(models.BatteryAnalysis{})
	if factors == nil {
		t.Fatal("expected a non-nil slice for a neutral analysis")
	}
	if len(factors) != 0 {
		t.Errorf("expected no factors for a zero-value analysis, got %+v", factors)
	}
}
