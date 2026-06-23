package agent

import (
	"fmt"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
)

// educationalDisclaimer is the canonical disclaimer applied to every report,
// regardless of source, so rule 8 is always satisfied.
const educationalDisclaimer = "This is an educational analysis generated from the provided telemetry. " +
	"It is not a manufacturer-certified diagnosis or professional repair advice."

// mockAgent produces a deterministic, useful report from the structured analysis
// and risk factors, with no external calls. It grounds every statement in the
// provided numbers and invents nothing.
type mockAgent struct{}

func newMockAgent() *mockAgent { return &mockAgent{} }

func (m *mockAgent) generateReport(a models.BatteryAnalysis, factors []models.RiskFactor) models.AgentReport {
	return models.AgentReport{
		Summary:               mockSummary(a, factors),
		MainCauses:            mockMainCauses(a, factors),
		Recommendations:       mockRecommendations(factors),
		MaintenanceNote:       mockMaintenanceNote(a),
		EducationalDisclaimer: educationalDisclaimer,
	}
}

func mockSummary(a models.BatteryAnalysis, factors []models.RiskFactor) string {
	base := fmt.Sprintf(
		"Across %d telemetry records, the estimated battery health score is %d out of 100, placing it in the %q band.",
		a.RecordCount, a.BatteryHealthScore, a.RiskLevel,
	)
	if countRealRisks(factors) == 0 {
		return base + " No major stress patterns stand out in this dataset."
	}
	return base + fmt.Sprintf(
		" %d usage pattern(s) contributed to the score, with thermal/charging/SOC stress of %d/%d/%d.",
		countRealRisks(factors), a.ThermalStressScore, a.ChargingStressScore, a.SOCStressScore,
	)
}

func mockMainCauses(a models.BatteryAnalysis, factors []models.RiskFactor) []string {
	causes := []string{}
	for _, f := range factors {
		if isPositiveFactor(f) {
			continue
		}
		causes = append(causes, fmt.Sprintf("%s (%s): %s", f.Title, f.Severity, f.Evidence))
	}
	if len(causes) == 0 {
		causes = append(causes, fmt.Sprintf(
			"No significant stress detected: peak battery temperature was %g°C and there were %d fast-charging records.",
			a.MaxBatteryTemp, a.FastChargingEvents,
		))
	}
	return causes
}

func mockRecommendations(factors []models.RiskFactor) []string {
	recs := []string{}
	seen := map[string]bool{}
	for _, f := range factors {
		if f.Recommendation == "" || seen[f.Recommendation] {
			continue
		}
		seen[f.Recommendation] = true
		recs = append(recs, f.Recommendation)
	}
	if len(recs) == 0 {
		recs = append(recs,
			"Continue moderate charging habits and avoid unnecessary DC fast charging.",
			"Keep the battery roughly between 20% and 80% for daily use.",
		)
	}
	return recs
}

func mockMaintenanceNote(a models.BatteryAnalysis) string {
	switch {
	case a.BatteryHealthScore >= 90:
		return "No action needed. Keep monitoring battery temperature during charging."
	case a.BatteryHealthScore >= 75:
		return "Generally healthy. Minor habit adjustments can help preserve long-term capacity."
	case a.BatteryHealthScore >= 60:
		return "Review charging and thermal habits; consider a routine battery check if the pattern continues."
	default:
		return "Elevated stress detected. A professional battery inspection is recommended to rule out underlying issues."
	}
}

// isPositiveFactor reports whether a factor is the "healthy usage" confirmation
// rather than an actual stress cause.
func isPositiveFactor(f models.RiskFactor) bool {
	return f.Category == models.CategoryGeneral && f.Severity == models.SeverityLow
}

func countRealRisks(factors []models.RiskFactor) int {
	n := 0
	for _, f := range factors {
		if !isPositiveFactor(f) {
			n++
		}
	}
	return n
}
