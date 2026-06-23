package tests

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/api"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/config"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
)

// postTwoCSVs uploads file_a / file_b (omit a field by passing an empty name).
func postTwoCSVs(router http.Handler, fieldA, contentA, fieldB, contentB string) *httptest.ResponseRecorder {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	if fieldA != "" {
		fw, _ := w.CreateFormFile(fieldA, "a.csv")
		io.WriteString(fw, contentA)
	}
	if fieldB != "" {
		fw, _ := w.CreateFormFile(fieldB, "b.csv")
		io.WriteString(fw, contentB)
	}
	w.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/compare", &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestCompareEndpoint(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := api.NewRouter(&config.Config{FrontendOrigin: "*"}, nil)

	healthy := csvFrom(validRow(), validRow())
	stressed := csvFrom("2026-06-01T08:05:00Z,95.0,58.0,400.0,120.0,120.0,30.0,90000.0,DC_FAST")

	rec := postTwoCSVs(router, "file_a", healthy, "file_b", stressed)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp models.CompareResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success {
		t.Fatal("expected success")
	}
	if resp.A.Analysis.RecordCount != 2 || resp.B.Analysis.RecordCount != 1 {
		t.Errorf("record counts wrong: A=%d B=%d", resp.A.Analysis.RecordCount, resp.B.Analysis.RecordCount)
	}
	if resp.A.Analysis.BatteryHealthScore == resp.B.Analysis.BatteryHealthScore {
		t.Errorf("expected different health scores for different sessions")
	}
}

func TestCompareMissingFileReturnsError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := api.NewRouter(&config.Config{FrontendOrigin: "*"}, nil)

	rec := postTwoCSVs(router, "file_a", csvFrom(validRow()), "", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
	var resp models.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Success || resp.Error == "" {
		t.Errorf("expected standardized error, got %+v", resp)
	}
}
