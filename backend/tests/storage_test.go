package tests

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/api"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/config"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/storage"
)

func newTestRepo(t *testing.T) *storage.Repository {
	t.Helper()
	repo, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { repo.Close() })
	return repo
}

func sampleSavedReport() *models.SavedReport {
	a := sampleAnalysis()
	return &models.SavedReport{
		SessionName:                 "Test Session",
		CreatedAt:                   "2026-06-22T10:00:00Z",
		RecordCount:                 a.RecordCount,
		BatteryHealthScore:          a.BatteryHealthScore,
		RiskLevel:                   a.RiskLevel,
		EstimatedDegradationPercent: a.EstimatedDegradationPercent,
		Analysis:                    a,
		RiskFactors:                 sampleFactors(),
		AgentReport: models.AgentReport{
			Summary:               "ok",
			MainCauses:            []string{"cause"},
			Recommendations:       []string{"rec"},
			MaintenanceNote:       "note",
			EducationalDisclaimer: "educational",
		},
	}
}

func TestDatabaseInitializes(t *testing.T) {
	if repo := newTestRepo(t); repo == nil {
		t.Fatal("expected a repository")
	}
}

func TestReportCanBeSaved(t *testing.T) {
	repo := newTestRepo(t)
	id, err := repo.Save(sampleSavedReport())
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if id <= 0 {
		t.Errorf("expected a positive id, got %d", id)
	}
}

func TestReportsCanBeListed(t *testing.T) {
	repo := newTestRepo(t)
	if _, err := repo.Save(sampleSavedReport()); err != nil {
		t.Fatalf("save: %v", err)
	}
	reports, err := repo.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(reports) != 1 {
		t.Fatalf("expected 1 report, got %d", len(reports))
	}
	if reports[0].SessionName != "Test Session" {
		t.Errorf("unexpected session name: %q", reports[0].SessionName)
	}
}

func TestReportCanBeRetrievedByID(t *testing.T) {
	repo := newTestRepo(t)
	id, err := repo.Save(sampleSavedReport())
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	got, err := repo.Get(id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.ID != id {
		t.Errorf("id mismatch: %d vs %d", got.ID, id)
	}
	if got.Analysis.BatteryHealthScore != sampleAnalysis().BatteryHealthScore {
		t.Error("analysis JSON did not round-trip")
	}
	if len(got.RiskFactors) != len(sampleFactors()) {
		t.Error("risk factors JSON did not round-trip")
	}
	if got.AgentReport.Summary != "ok" {
		t.Error("agent report JSON did not round-trip")
	}
}

func TestReportCanBeDeleted(t *testing.T) {
	repo := newTestRepo(t)
	id, err := repo.Save(sampleSavedReport())
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if err := repo.Delete(id); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := repo.Get(id); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestSavingWithoutAnalysisReturnsError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := newTestRepo(t)
	router := api.NewRouter(&config.Config{FrontendOrigin: "*"}, repo)

	rec := postJSON(router, "/api/reports", map[string]any{"session_name": "Nope"})
	var resp models.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Success {
		t.Fatal("expected success=false when no analysis exists")
	}
	if resp.Error == "" {
		t.Error("expected an error message")
	}
}

func TestInvalidReportIDReturnsError(t *testing.T) {
	repo := newTestRepo(t)
	if _, err := repo.Get(99999); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("expected ErrNotFound for a missing id, got %v", err)
	}
	if err := repo.Delete(99999); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("expected ErrNotFound deleting a missing id, got %v", err)
	}
}
