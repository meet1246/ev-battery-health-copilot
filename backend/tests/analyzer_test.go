package tests

import (
	"errors"
	"testing"
	"time"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/analyzer"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
)

// makeRecord builds a telemetry record; only the fields relevant to scoring vary.
func makeRecord(soc, temp, power, mileage float64, charger string) models.TelemetryRecord {
	return models.TelemetryRecord{
		Timestamp:     time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC),
		SOC:           soc,
		BatteryTemp:   temp,
		Voltage:       380,
		Current:       10,
		ChargingPower: power,
		OutsideTemp:   20,
		Mileage:       mileage,
		ChargerType:   charger,
	}
}

func repeat(r models.TelemetryRecord, n int) []models.TelemetryRecord {
	out := make([]models.TelemetryRecord, n)
	for i := range out {
		out[i] = r
	}
	return out
}

// healthyRecords: mild temps, mid SOC, slow Level 2 charging, low mileage.
func healthyRecords() []models.TelemetryRecord {
	return repeat(makeRecord(55, 25, 7, 10000, models.ChargerLevel2), 50)
}

// expectedRisk mirrors the documented risk bands for cross-checking.
func expectedRisk(score int) string {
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

func mustAnalyze(t *testing.T, records []models.TelemetryRecord) models.BatteryAnalysis {
	t.Helper()
	a, err := analyzer.Analyze(records)
	if err != nil {
		t.Fatalf("unexpected analyze error: %v", err)
	}
	return a
}

func TestPerfectHealthyDataGivesHighScore(t *testing.T) {
	a := mustAnalyze(t, healthyRecords())
	if a.BatteryHealthScore < 90 {
		t.Fatalf("expected healthy score >= 90, got %d", a.BatteryHealthScore)
	}
	if a.RiskLevel != "Excellent" {
		t.Fatalf("expected risk Excellent, got %q", a.RiskLevel)
	}
}

func TestHighTemperatureLowersScore(t *testing.T) {
	baseline := mustAnalyze(t, healthyRecords()).BatteryHealthScore
	// Max temp > 55 and avg temp > 40 trigger the largest thermal penalties.
	a := mustAnalyze(t, repeat(makeRecord(55, 58, 7, 10000, models.ChargerLevel2), 50))
	if a.BatteryHealthScore >= baseline {
		t.Fatalf("hot data should lower score below %d, got %d", baseline, a.BatteryHealthScore)
	}
	if a.MaxBatteryTemp != 58 {
		t.Errorf("expected max battery temp 58, got %v", a.MaxBatteryTemp)
	}
}

func TestFrequentFastChargingLowersScore(t *testing.T) {
	baseline := mustAnalyze(t, healthyRecords()).BatteryHealthScore
	a := mustAnalyze(t, repeat(makeRecord(50, 25, 120, 10000, models.ChargerDCFast), 30))
	if a.BatteryHealthScore >= baseline {
		t.Fatalf("frequent fast charging should lower score below %d, got %d", baseline, a.BatteryHealthScore)
	}
	if a.FastChargingEvents != 30 {
		t.Errorf("expected 30 fast charging events, got %d", a.FastChargingEvents)
	}
}

func TestHighSOCTimeLowersScore(t *testing.T) {
	baseline := mustAnalyze(t, healthyRecords()).BatteryHealthScore
	a := mustAnalyze(t, repeat(makeRecord(95, 25, 7, 10000, models.ChargerLevel2), 40))
	if a.BatteryHealthScore >= baseline {
		t.Fatalf("high SOC time should lower score below %d, got %d", baseline, a.BatteryHealthScore)
	}
	if a.TimeAbove80Percent != 100 {
		t.Errorf("expected time above 80%% to be 100, got %v", a.TimeAbove80Percent)
	}
}

func TestLowSOCTimeLowersScore(t *testing.T) {
	baseline := mustAnalyze(t, healthyRecords()).BatteryHealthScore
	a := mustAnalyze(t, repeat(makeRecord(5, 25, 0, 10000, models.ChargerLevel2), 40))
	if a.BatteryHealthScore >= baseline {
		t.Fatalf("low SOC time should lower score below %d, got %d", baseline, a.BatteryHealthScore)
	}
	if a.LowSOCEvents != 40 {
		t.Errorf("expected 40 low SOC events, got %d", a.LowSOCEvents)
	}
}

func TestHighMileageLowersScore(t *testing.T) {
	baseline := mustAnalyze(t, healthyRecords()).BatteryHealthScore
	a := mustAnalyze(t, repeat(makeRecord(55, 25, 7, 300000, models.ChargerLevel2), 30))
	if a.BatteryHealthScore >= baseline {
		t.Fatalf("high mileage should lower score below %d, got %d", baseline, a.BatteryHealthScore)
	}
	if a.EstimatedDegradationPercent <= 0 {
		t.Errorf("expected positive degradation for high mileage, got %v", a.EstimatedDegradationPercent)
	}
}

func TestRiskLevelClassification(t *testing.T) {
	datasets := map[string][]models.TelemetryRecord{
		"healthy":  healthyRecords(),
		"hot":      repeat(makeRecord(55, 58, 7, 10000, models.ChargerLevel2), 50),
		"degraded": repeat(makeRecord(95, 58, 240, 300000, models.ChargerDCFast), 50),
	}
	for name, records := range datasets {
		a := mustAnalyze(t, records)
		if got, want := a.RiskLevel, expectedRisk(a.BatteryHealthScore); got != want {
			t.Errorf("%s: risk %q does not match score %d (want %q)", name, got, a.BatteryHealthScore, want)
		}
	}
	// Healthy data should land in the top band specifically.
	if r := mustAnalyze(t, healthyRecords()).RiskLevel; r != "Excellent" {
		t.Errorf("healthy risk = %q, want Excellent", r)
	}
}

func TestEmptyInputReturnsError(t *testing.T) {
	_, err := analyzer.Analyze(nil)
	if err == nil {
		t.Fatal("expected an error for empty input")
	}
	if !errors.Is(err, analyzer.ErrNoRecords) {
		t.Fatalf("expected ErrNoRecords, got %v", err)
	}
}

func TestScoresAreClamped(t *testing.T) {
	// Brutal mixed dataset: extreme heat, max power, huge mileage, and a mix of
	// very high and very low SOC to trigger every penalty at once.
	brutal := append(
		repeat(makeRecord(99, 80, 350, 999999, models.ChargerDCFast), 30),
		repeat(makeRecord(1, 80, 350, 999999, models.ChargerDCFast), 30)...,
	)
	a := mustAnalyze(t, brutal)

	scores := map[string]int{
		"thermal":  a.ThermalStressScore,
		"charging": a.ChargingStressScore,
		"soc":      a.SOCStressScore,
		"health":   a.BatteryHealthScore,
	}
	for name, s := range scores {
		if s < 0 || s > 100 {
			t.Errorf("%s score out of range: %d", name, s)
		}
	}
	if a.BatteryHealthScore != 0 {
		t.Errorf("expected health score clamped to 0 under extreme stress, got %d", a.BatteryHealthScore)
	}
	if a.EstimatedDegradationPercent < 0 || a.EstimatedDegradationPercent > 100 {
		t.Errorf("degradation out of range: %v", a.EstimatedDegradationPercent)
	}
}
