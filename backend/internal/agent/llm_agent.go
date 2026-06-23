// Package agent explains a battery analysis in plain language. It uses the
// OpenAI API when a key is configured and a deterministic mock otherwise.
//
// The agent ONLY explains the structured analysis and risk factors computed by
// the backend — it never produces or alters the scores. Any OpenAI or parsing
// failure falls back to the mock, so the analyze endpoint never fails because of
// the LLM.
package agent

import (
	"context"
	"log/slog"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/config"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
)

// Report sources.
const (
	SourceOpenAI = "openai"
	SourceMock   = "mock"
)

// Agent generates explanations, preferring OpenAI when configured.
type Agent struct {
	client *openAIClient // nil when no API key is configured
	mock   *mockAgent
}

// New builds an Agent from config. With no OPENAI_API_KEY, only the mock is used.
func New(cfg *config.Config) *Agent {
	a := &Agent{mock: newMockAgent()}
	if cfg != nil && cfg.OpenAIAPIKey != "" {
		a.client = newOpenAIClient(cfg.OpenAIAPIKey, cfg.OpenAIModel)
	}
	return a
}

// GenerateReport returns an explanation plus its source ("openai" or "mock").
// It never returns an error: OpenAI/parse failures fall back to the mock.
func (a *Agent) GenerateReport(ctx context.Context, analysis models.BatteryAnalysis, factors []models.RiskFactor) (models.AgentReport, string) {
	if a.client != nil {
		report, err := a.client.generateReport(ctx, analysis, factors)
		switch {
		case err != nil:
			slog.Warn("LLM agent call failed; using mock fallback", "error", err)
		case !isComplete(report):
			slog.Warn("LLM agent returned an incomplete report; using mock fallback")
		default:
			return finalize(report), SourceOpenAI
		}
	}
	return a.mock.generateReport(analysis, factors), SourceMock
}

// isComplete reports whether the model returned the essential fields.
func isComplete(r models.AgentReport) bool {
	return r.Summary != "" && len(r.MainCauses) > 0 && len(r.Recommendations) > 0
}

// finalize guarantees every section is populated and forces the canonical
// disclaimer regardless of what the model returned (rule 8).
func finalize(r models.AgentReport) models.AgentReport {
	if r.MaintenanceNote == "" {
		r.MaintenanceNote = "Monitor battery temperature during charging and review habits periodically."
	}
	r.EducationalDisclaimer = educationalDisclaimer
	return r
}
