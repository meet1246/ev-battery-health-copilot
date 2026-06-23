package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
)

// qaSystemPrompt constrains the QA agent to the provided context only.
const qaSystemPrompt = `You are an EV battery health assistant answering questions about one uploaded telemetry analysis.

Rules:
1. Use only the provided analysis, risk factors, and report.
2. Do not invent values.
3. If the question asks for data that is not available, say that the uploaded telemetry does not include enough information.
4. Do not claim this is manufacturer-certified.
5. Keep answers clear and practical.
6. Do not provide unsafe vehicle repair instructions.
7. This is an educational analysis tool.`

const qaEducationalNote = "This is educational analysis, not professional repair advice."

// AnswerQuestion answers a question grounded in the given analysis context,
// returning the answer and its source ("openai" or "mock"). It never errors:
// any OpenAI failure falls back to the deterministic mock.
func (a *Agent) AnswerQuestion(ctx context.Context, question string, analysis models.BatteryAnalysis, factors []models.RiskFactor, report models.AgentReport) (string, string) {
	if a.client != nil {
		answer, err := a.client.complete(ctx, qaSystemPrompt, buildQAUserPrompt(question, analysis, factors, report))
		if err != nil {
			slog.Warn("QA agent call failed; using mock fallback", "error", err)
		} else if strings.TrimSpace(answer) != "" {
			return strings.TrimSpace(answer), SourceOpenAI
		}
	}
	return mockAnswer(question, analysis, factors, report), SourceMock
}

// buildQAUserPrompt serializes the context and appends the question.
func buildQAUserPrompt(question string, analysis models.BatteryAnalysis, factors []models.RiskFactor, report models.AgentReport) string {
	if factors == nil {
		factors = []models.RiskFactor{}
	}
	payload := struct {
		Analysis    models.BatteryAnalysis `json:"analysis"`
		RiskFactors []models.RiskFactor    `json:"risk_factors"`
		AgentReport models.AgentReport     `json:"agent_report"`
	}{analysis, factors, report}

	data, _ := json.MarshalIndent(payload, "", "  ")
	return "Context (the only data you may use):\n" + string(data) +
		"\n\nQuestion: " + question +
		"\n\nAnswer using only the context above."
}

// mockAnswer produces a deterministic, grounded answer using keyword matching.
func mockAnswer(question string, a models.BatteryAnalysis, factors []models.RiskFactor, report models.AgentReport) string {
	q := strings.ToLower(question)

	switch {
	case containsAny(q, "improve", "better", "reduce", "what should i", "how can i", "change first", "fix"):
		recs := report.Recommendations
		if len(recs) == 0 {
			recs = []string{"Use Level 2 charging for routine charging and keep the battery roughly between 20% and 80%."}
		}
		return "To improve battery health: " + strings.Join(recs, " ") + " " + qaEducationalNote

	case containsAny(q, "fast charg", "dc fast", "supercharg"):
		if f, ok := findRealCategory(factors, models.CategoryCharging); ok {
			return fmt.Sprintf("Charging habits are a contributor (%s severity). %s Recommended: %s", f.Severity, f.Evidence, f.Recommendation)
		}
		return fmt.Sprintf("Fast charging does not stand out as a major issue here: %d fast-charging records with a peak power of %g kW.", a.FastChargingEvents, a.MaxChargingPower)

	case containsAny(q, "temperature", "temp", "hot", "thermal", "heat"):
		if f, ok := findRealCategory(factors, models.CategoryThermal); ok {
			return fmt.Sprintf("Temperature contributed to the score (%s severity). %s Recommended: %s", f.Severity, f.Evidence, f.Recommendation)
		}
		return fmt.Sprintf("Temperature looks healthy in this dataset: max %g°C and average %g°C, both within normal ranges.", a.MaxBatteryTemp, a.AvgBatteryTemp)

	case containsAny(q, "100%", "80%", "soc", "state of charge", "charge to", "full"):
		if f, ok := findRealCategory(factors, models.CategoryStateOfCharge); ok {
			return fmt.Sprintf("State-of-charge habits matter here (%s severity). %s Recommended: %s", f.Severity, f.Evidence, f.Recommendation)
		}
		return fmt.Sprintf("For longevity, keeping daily charging around 20–80%% helps. Here, time above 80%% was %g%% and time below 10%% was %g%%.", a.TimeAbove80Percent, a.TimeBelow10Percent)

	case containsAny(q, "degradation", "degrade", "wear", "capacity", "aging"):
		return fmt.Sprintf("The estimated degradation is %g%%. It is an educational estimate that combines mileage with observed stress (thermal %d, charging %d, SOC %d) — not a manufacturer-certified capacity measurement.",
			a.EstimatedDegradationPercent, a.ThermalStressScore, a.ChargingStressScore, a.SOCStressScore)

	case containsAny(q, "biggest", "main", "most", "top", "worst", "primary"):
		if f, ok := topFactor(factors); ok {
			return fmt.Sprintf("The most significant factor is %q (%s): %s Recommended: %s", f.Title, f.Severity, f.Evidence, f.Recommendation)
		}
		return "No significant risk factors were detected; the uploaded telemetry shows a healthy usage pattern."

	default:
		// Covers "why is my risk ...", "what caused ...", "score", and anything else.
		return explainScore(a, factors)
	}
}

func explainScore(a models.BatteryAnalysis, factors []models.RiskFactor) string {
	base := fmt.Sprintf("The battery health score is %d/100 (%s). ", a.BatteryHealthScore, a.RiskLevel)
	real := realFactors(factors)
	if len(real) == 0 {
		return base + "No major stress patterns were detected in the uploaded telemetry. " + qaEducationalNote
	}
	parts := make([]string, 0, len(real))
	for _, f := range real {
		parts = append(parts, fmt.Sprintf("%s (%s)", f.Title, f.Severity))
	}
	return base + "The main contributors were: " + strings.Join(parts, "; ") + ". " + qaEducationalNote
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// realFactors returns the non-positive (actual stress) factors.
func realFactors(factors []models.RiskFactor) []models.RiskFactor {
	out := make([]models.RiskFactor, 0, len(factors))
	for _, f := range factors {
		if !isPositiveFactor(f) {
			out = append(out, f)
		}
	}
	return out
}

func findRealCategory(factors []models.RiskFactor, category string) (models.RiskFactor, bool) {
	for _, f := range factors {
		if !isPositiveFactor(f) && f.Category == category {
			return f, true
		}
	}
	return models.RiskFactor{}, false
}

func topFactor(factors []models.RiskFactor) (models.RiskFactor, bool) {
	var top models.RiskFactor
	found := false
	for _, f := range realFactors(factors) {
		if !found || severityRank(f.Severity) > severityRank(top.Severity) {
			top = f
			found = true
		}
	}
	return top, found
}

func severityRank(severity string) int {
	switch severity {
	case models.SeverityCritical:
		return 4
	case models.SeverityHigh:
		return 3
	case models.SeverityMedium:
		return 2
	case models.SeverityLow:
		return 1
	default:
		return 0
	}
}
