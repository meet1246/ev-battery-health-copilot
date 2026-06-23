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

func newAPIRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return api.NewRouter(&config.Config{FrontendOrigin: "*"}, nil)
}

// postMultipartCSV uploads content as a multipart "file" field.
func postMultipartCSV(router http.Handler, path, content string) *httptest.ResponseRecorder {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	fw, _ := w.CreateFormFile("file", "data.csv")
	io.WriteString(fw, content)
	w.Close()

	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestHealthEndpoint(t *testing.T) {
	router := newAPIRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var resp api.HealthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Status != "ok" {
		t.Errorf("expected status ok, got %q", resp.Status)
	}
	if resp.Service == "" || resp.Version == "" {
		t.Error("expected service and version to be set")
	}
}

func TestUploadEndpoint(t *testing.T) {
	router := newAPIRouter()

	rec := postMultipartCSV(router, "/api/upload", csvFrom(validRow(), validRow()))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp models.UploadResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !resp.Success {
		t.Fatalf("expected success, got body: %s", rec.Body.String())
	}
	if resp.RecordCount != 2 {
		t.Errorf("expected 2 records, got %d", resp.RecordCount)
	}
}

func TestUploadEndpointInvalidCSVUsesStandardError(t *testing.T) {
	router := newAPIRouter()

	// Missing the charger_type column → structural error.
	badHeader := "timestamp,soc,battery_temp,voltage,current,charging_power,outside_temp,mileage"
	rec := postMultipartCSV(router, "/api/upload", badHeader+"\n"+validRow()+"\n")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
	var resp models.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Success {
		t.Error("expected success=false")
	}
	if resp.Error == "" {
		t.Error("expected a standardized error message")
	}
	if resp.Details == nil {
		t.Error("expected a non-nil details array in the standardized error")
	}
}

func TestAnalyzeEndpointUsesStandardErrorForBadJSON(t *testing.T) {
	router := newAPIRouter()

	req := httptest.NewRequest(http.MethodPost, "/api/analyze", bytes.NewReader([]byte("{not json")))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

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
