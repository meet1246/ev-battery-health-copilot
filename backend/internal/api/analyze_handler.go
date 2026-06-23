package api

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/agent"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/analyzer"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/parser"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/risk"
)

// AnalyzeHandler runs the battery analysis engine over telemetry, then asks the
// agent to explain it. It accepts either a multipart CSV upload (form field
// "file", preferred) or a JSON body of the form {"records": [...]}. CSV input is
// parsed and validated first, so an invalid CSV returns the same validation
// errors as /api/upload. The agent never affects the scores and never fails the
// request (it falls back to the mock).
func AnalyzeHandler(ag *agent.Agent, store *analysisContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		var records []models.TelemetryRecord

		if strings.HasPrefix(c.ContentType(), "application/json") {
			var body struct {
				Records []models.TelemetryRecord `json:"records"`
			}
			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, models.NewErrorResponse("Invalid JSON body", err.Error()))
				return
			}
			records = body.Records
		} else {
			parsed, ok := parseUploadedCSV(c)
			if !ok {
				return // parseUploadedCSV already wrote the response
			}
			records = parsed
		}

		analysis, err := analyzer.Analyze(records)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse("No records to analyze", err.Error()))
			return
		}

		factors := risk.Evaluate(analysis)
		report, source := ag.GenerateReport(c.Request.Context(), analysis, factors)

		// Store as the latest context so /api/ask can answer questions about it.
		store.update(analysis, factors, report)

		slog.Info("analysis completed",
			"record_count", analysis.RecordCount,
			"health_score", analysis.BatteryHealthScore,
			"risk_level", analysis.RiskLevel,
			"risk_factors", len(factors),
			"agent_source", source,
		)

		c.JSON(http.StatusOK, models.AnalyzeResponse{
			Success:     true,
			Records:     records,
			Analysis:    analysis,
			RiskFactors: factors,
			AgentReport: report,
			AgentSource: source,
		})
	}
}

// parseUploadedCSV reads and validates the multipart "file" field. It writes a
// standardized error (or the validation-error response) and returns ok=false on
// any failure.
func parseUploadedCSV(c *gin.Context) ([]models.TelemetryRecord, bool) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			"No file uploaded",
			`expected a multipart form field named "file" or a JSON body with "records"`,
		))
		return nil, false
	}

	slog.Info("upload received", "filename", fileHeader.Filename, "size_bytes", fileHeader.Size)

	if fileHeader.Size > maxUploadBytes {
		c.JSON(http.StatusRequestEntityTooLarge, models.NewErrorResponse(
			"File too large", "maximum upload size is 5 MB",
		))
		return nil, false
	}

	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse("Could not open uploaded file"))
		return nil, false
	}
	defer file.Close()

	records, validationErrors, parseErr := parser.ParseTelemetryCSV(file)
	if parseErr != nil {
		var pe *parser.ParseError
		if errors.As(parseErr, &pe) {
			slog.Warn("CSV rejected (structural)", "error", pe.Message, "details", pe.Details)
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(pe.Message, pe.Details...))
		} else {
			slog.Warn("CSV rejected (structural)", "error", parseErr.Error())
			c.JSON(http.StatusBadRequest, models.NewErrorResponse("Invalid CSV file", parseErr.Error()))
		}
		return nil, false
	}
	if len(validationErrors) > 0 {
		slog.Warn("telemetry validation failed", "error_count", len(validationErrors))
		c.JSON(http.StatusOK, models.UploadResponse{
			Success:          false,
			RecordCount:      0,
			Records:          []models.TelemetryRecord{},
			ValidationErrors: validationErrors,
		})
		return nil, false
	}

	return records, true
}
