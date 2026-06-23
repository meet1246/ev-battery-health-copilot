package api

import (
	"sync"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
)

// analysisContext holds the most recent successful analysis in memory so the
// /api/ask endpoint can answer questions grounded in it. It is safe for
// concurrent use. This is intentionally process-local for now; persistence
// (SQLite) arrives in a later phase.
type analysisContext struct {
	mu          sync.RWMutex
	set         bool
	analysis    models.BatteryAnalysis
	riskFactors []models.RiskFactor
	report      models.AgentReport
}

func newAnalysisContext() *analysisContext {
	return &analysisContext{}
}

// update replaces the stored context with the latest analysis.
func (c *analysisContext) update(analysis models.BatteryAnalysis, factors []models.RiskFactor, report models.AgentReport) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.set = true
	c.analysis = analysis
	c.riskFactors = factors
	c.report = report
}

// snapshot returns the stored context and whether one has been set yet.
func (c *analysisContext) snapshot() (models.BatteryAnalysis, []models.RiskFactor, models.AgentReport, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.analysis, c.riskFactors, c.report, c.set
}
