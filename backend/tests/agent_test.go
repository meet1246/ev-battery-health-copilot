package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/agent"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/api"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/config"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
)

func sampleAnalysis() models.BatteryAnalysis {
	return models.BatteryAnalysis{
		RecordCount: 126, AvgBatteryTemp: 32.4, MaxBatteryTemp: 43.9, MinBatteryTemp: 21.6,
		AvgSOC: 57, MaxSOC: 76, MinSOC: 31.8,
		FastChargingEvents: 16, HighTempEvents: 0, LowSOCEvents: 0,
		TimeAbove80Percent: 0, TimeBelow10Percent: 0,
		AvgChargingPower: 28, MaxChargingPower: 124,
		ThermalStressScore: 26, ChargingStressScore: 27, SOCStressScore: 0,
		EstimatedDegradationPercent: 1.9, BatteryHealthScore: 85, RiskLevel: "Good",
	}
}

func sampleFactors() []models.RiskFactor {
	return []models.RiskFactor{{
		Title:          "Frequent DC Fast Charging",
		Severity:       "High",
		Evidence:       "The session contains 16 DC fast charging records.",
		Recommendation: "Use Level 2 charging for daily charging when possible and reserve DC fast charging for long trips.",
		Category:       "Charging",
	}}
}

func sampleRecords() []models.TelemetryRecord {
	base := time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC)
	recs := make([]models.TelemetryRecord, 0, 12)
	for i := 0; i < 12; i++ {
		recs = append(recs, models.TelemetryRecord{
			Timestamp:     base.Add(time.Duration(i) * 5 * time.Minute),
			SOC:           50,
			BatteryTemp:   25,
			Voltage:       380,
			Current:       10,
			ChargingPower: 7,
			OutsideTemp:   20,
			Mileage:       10000,
			ChargerType:   "LEVEL_2",
		})
	}
	return recs
}

func TestMockAgentReturnsValidReport(t *testing.T) {
	ag := agent.New(&config.Config{}) // no API key → mock
	report, source := ag.GenerateReport(context.Background(), sampleAnalysis(), sampleFactors())
	if source != agent.SourceMock {
		t.Fatalf("expected mock source, got %q", source)
	}
	if report.Summary == "" || len(report.MainCauses) == 0 || len(report.Recommendations) == 0 {
		t.Errorf("mock report is incomplete: %+v", report)
	}
}

func TestMockAgentIncludesDisclaimer(t *testing.T) {
	ag := agent.New(&config.Config{})
	report, _ := ag.GenerateReport(context.Background(), sampleAnalysis(), sampleFactors())
	if report.EducationalDisclaimer == "" {
		t.Fatal("expected an educational disclaimer")
	}
	if !strings.Contains(strings.ToLower(report.EducationalDisclaimer), "educational") {
		t.Errorf("disclaimer should mention it is educational: %q", report.EducationalDisclaimer)
	}
}

func TestAgentHandlesMissingAPIKey(t *testing.T) {
	ag := agent.New(&config.Config{OpenAIAPIKey: ""})
	_, source := ag.GenerateReport(context.Background(), sampleAnalysis(), sampleFactors())
	if source != agent.SourceMock {
		t.Fatalf("expected mock when no API key is set, got %q", source)
	}
}

func TestAnalyzeEndpointWorksWithoutAPIKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := api.NewRouter(&config.Config{FrontendOrigin: "*"}, nil)

	payload, _ := json.Marshal(map[string]any{"records": sampleRecords()})
	req := httptest.NewRequest(http.MethodPost, "/api/analyze", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp models.AnalyzeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("could not decode response: %v", err)
	}
	if resp.AgentSource != agent.SourceMock {
		t.Errorf("expected agent_source mock without an API key, got %q", resp.AgentSource)
	}
	if resp.AgentReport.Summary == "" {
		t.Error("expected a non-empty agent report")
	}
}

func TestLLMFailureFallsBackToMock(t *testing.T) {
	// Stub OpenAI server that always fails.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		io.WriteString(w, `{"error":{"message":"boom"}}`)
	}))
	defer srv.Close()

	original := agent.OpenAIEndpoint
	agent.OpenAIEndpoint = srv.URL
	defer func() { agent.OpenAIEndpoint = original }()

	ag := agent.New(&config.Config{OpenAIAPIKey: "test-key", OpenAIModel: "gpt-4o-mini"})
	report, source := ag.GenerateReport(context.Background(), sampleAnalysis(), sampleFactors())
	if source != agent.SourceMock {
		t.Fatalf("expected fallback to mock on LLM failure, got %q", source)
	}
	if report.Summary == "" {
		t.Error("expected a valid fallback report after LLM failure")
	}
}

func TestAgentReportDoesNotInventFields(t *testing.T) {
	a := sampleAnalysis()
	ag := agent.New(&config.Config{})
	report, _ := ag.GenerateReport(context.Background(), a, sampleFactors())

	// Grounded in the provided numbers (not invented).
	if !strings.Contains(report.Summary, fmt.Sprintf("%d", a.RecordCount)) {
		t.Errorf("summary should reference record count %d: %q", a.RecordCount, report.Summary)
	}
	if !strings.Contains(report.Summary, fmt.Sprintf("%d", a.BatteryHealthScore)) {
		t.Errorf("summary should reference health score %d: %q", a.BatteryHealthScore, report.Summary)
	}

	// The serialized report contains only the known fields — no invented keys.
	data, _ := json.Marshal(report)
	var asMap map[string]any
	if err := json.Unmarshal(data, &asMap); err != nil {
		t.Fatalf("could not re-decode report: %v", err)
	}
	allowed := map[string]bool{
		"summary": true, "main_causes": true, "recommendations": true,
		"maintenance_note": true, "educational_disclaimer": true,
	}
	for k := range asMap {
		if !allowed[k] {
			t.Errorf("unexpected (invented) field in agent report: %q", k)
		}
	}
}

func TestAgentReportHasAllSections(t *testing.T) {
	ag := agent.New(&config.Config{})
	report, _ := ag.GenerateReport(context.Background(), sampleAnalysis(), sampleFactors())

	if report.Summary == "" {
		t.Error("missing summary")
	}
	if len(report.MainCauses) == 0 {
		t.Error("missing main_causes")
	}
	if len(report.Recommendations) == 0 {
		t.Error("missing recommendations")
	}
	if report.MaintenanceNote == "" {
		t.Error("missing maintenance_note")
	}
	if report.EducationalDisclaimer == "" {
		t.Error("missing educational_disclaimer")
	}
}
