package api

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/analyzer"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/parser"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/risk"
)

// CompareHandler analyzes two telemetry CSVs and returns both analyses + risk
// factors for a side-by-side comparison. It is deterministic (no LLM) and does
// not affect the latest-analysis context used by chat/reports.
func CompareHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		recordsA, ok := readNamedCSV(c, "file_a")
		if !ok {
			return
		}
		recordsB, ok := readNamedCSV(c, "file_b")
		if !ok {
			return
		}

		analysisA, errA := analyzer.Analyze(recordsA)
		if errA != nil {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse("Session A has no records to analyze."))
			return
		}
		analysisB, errB := analyzer.Analyze(recordsB)
		if errB != nil {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse("Session B has no records to analyze."))
			return
		}

		slog.Info("comparison completed",
			"health_a", analysisA.BatteryHealthScore,
			"health_b", analysisB.BatteryHealthScore,
		)

		c.JSON(http.StatusOK, models.CompareResponse{
			Success: true,
			A:       models.SessionSummary{Analysis: analysisA, RiskFactors: risk.Evaluate(analysisA)},
			B:       models.SessionSummary{Analysis: analysisB, RiskFactors: risk.Evaluate(analysisB)},
		})
	}
}

// readNamedCSV reads and validates a named multipart file. It writes a
// standardized error and returns ok=false on any failure.
func readNamedCSV(c *gin.Context, field string) ([]models.TelemetryRecord, bool) {
	fileHeader, err := c.FormFile(field)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(fmt.Sprintf("Missing file field %q.", field)))
		return nil, false
	}
	if fileHeader.Size > maxUploadBytes {
		c.JSON(http.StatusRequestEntityTooLarge, models.NewErrorResponse(
			fmt.Sprintf("%s is too large (max 5 MB).", field),
		))
		return nil, false
	}

	f, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.NewErrorResponse("Could not open uploaded file."))
		return nil, false
	}
	defer f.Close()

	records, validationErrors, parseErr := parser.ParseTelemetryCSV(f)
	if parseErr != nil {
		var pe *parser.ParseError
		if errors.As(parseErr, &pe) {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(fmt.Sprintf("%s: %s", field, pe.Message), pe.Details...))
		} else {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse(fmt.Sprintf("%s: invalid CSV file", field), parseErr.Error()))
		}
		return nil, false
	}
	if len(validationErrors) > 0 {
		details := make([]string, 0, 5)
		for i, ve := range validationErrors {
			if i >= 5 {
				break
			}
			details = append(details, fmt.Sprintf("row %d · %s: %s", ve.Row, ve.Field, ve.Message))
		}
		c.JSON(http.StatusBadRequest, models.NewErrorResponse(
			fmt.Sprintf("%s failed validation (%d issue(s)).", field, len(validationErrors)),
			details...,
		))
		return nil, false
	}

	return records, true
}
