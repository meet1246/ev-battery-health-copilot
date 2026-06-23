package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/agent"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/api"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/config"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
)

func postJSON(router http.Handler, path string, body any) *httptest.ResponseRecorder {
	payload, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestAskEmptyQuestionReturnsValidationError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := api.NewRouter(&config.Config{FrontendOrigin: "*"}, nil)

	rec := postJSON(router, "/api/ask", map[string]any{"question": "   "})
	var resp models.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Success {
		t.Fatal("expected success=false for an empty question")
	}
	if resp.Error == "" {
		t.Error("expected a validation error message")
	}
}

func TestAskQuestionTooLongReturnsValidationError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := api.NewRouter(&config.Config{FrontendOrigin: "*"}, nil)

	rec := postJSON(router, "/api/ask", map[string]any{"question": strings.Repeat("a", 600)})
	var resp models.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Success {
		t.Fatal("expected success=false for an over-long question")
	}
	if !strings.Contains(resp.Error, "500") {
		t.Errorf("expected a length error mentioning the 500-char limit, got %q", resp.Error)
	}
}

func TestAskBeforeAnalysisReturnsNoContextError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := api.NewRouter(&config.Config{FrontendOrigin: "*"}, nil)

	rec := postJSON(router, "/api/ask", map[string]any{"question": "Why is my risk medium?"})
	var resp models.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Success {
		t.Fatal("expected success=false before any analysis")
	}
	if !strings.Contains(resp.Error, "No battery analysis") {
		t.Errorf("expected the no-context error, got %q", resp.Error)
	}
}

func TestAskAfterAnalysisReturnsAnswer(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := api.NewRouter(&config.Config{FrontendOrigin: "*"}, nil)

	// Populate the latest-analysis context.
	arec := postJSON(router, "/api/analyze", map[string]any{"records": sampleRecords()})
	if arec.Code != http.StatusOK {
		t.Fatalf("analyze failed: %d %s", arec.Code, arec.Body.String())
	}

	rec := postJSON(router, "/api/ask", map[string]any{"question": "What is the biggest risk factor?"})
	var resp models.AskResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success {
		t.Fatalf("expected success, got body: %s", rec.Body.String())
	}
	if resp.Answer == "" {
		t.Error("expected a non-empty answer")
	}
	if resp.AgentSource != agent.SourceMock {
		t.Errorf("expected mock source, got %q", resp.AgentSource)
	}
}

func TestMockQAWorksWithoutAPIKey(t *testing.T) {
	ag := agent.New(&config.Config{})
	answer, source := ag.AnswerQuestion(
		context.Background(),
		"How can I improve battery health?",
		sampleAnalysis(),
		sampleFactors(),
		models.AgentReport{Recommendations: []string{"Use Level 2 charging for daily charging."}},
	)
	if source != agent.SourceMock {
		t.Fatalf("expected mock source, got %q", source)
	}
	if answer == "" {
		t.Error("expected a non-empty answer")
	}
}

func TestQAFailureFallsBackToMock(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		io.WriteString(w, `{"error":{"message":"boom"}}`)
	}))
	defer srv.Close()

	original := agent.OpenAIEndpoint
	agent.OpenAIEndpoint = srv.URL
	defer func() { agent.OpenAIEndpoint = original }()

	ag := agent.New(&config.Config{OpenAIAPIKey: "test-key", OpenAIModel: "gpt-4o-mini"})
	answer, source := ag.AnswerQuestion(context.Background(), "Why is my risk medium?", sampleAnalysis(), sampleFactors(), models.AgentReport{})
	if source != agent.SourceMock {
		t.Fatalf("expected mock fallback on QA failure, got %q", source)
	}
	if answer == "" {
		t.Error("expected a fallback answer")
	}
}

func TestQADoesNotCrashOnMissingFields(t *testing.T) {
	ag := agent.New(&config.Config{})
	// Zero-value analysis, nil factors, empty report must not panic.
	answer, source := ag.AnswerQuestion(context.Background(), "what caused my score to drop?", models.BatteryAnalysis{}, nil, models.AgentReport{})
	if source != agent.SourceMock {
		t.Fatalf("expected mock source, got %q", source)
	}
	if answer == "" {
		t.Error("expected a non-empty answer even with missing fields")
	}
}
