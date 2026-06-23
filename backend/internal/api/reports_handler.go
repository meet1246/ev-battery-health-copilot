package api

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/storage"
)

const storageUnavailable = "Report storage is unavailable."

// SaveReportHandler persists the latest analysis as a named report.
func SaveReportHandler(repo *storage.Repository, store *analysisContext) gin.HandlerFunc {
	return func(c *gin.Context) {
		if repo == nil {
			c.JSON(http.StatusServiceUnavailable, models.NewErrorResponse(storageUnavailable))
			return
		}

		var req models.SaveReportRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse("Invalid request body."))
			return
		}

		analysis, factors, report, ok := store.snapshot()
		if !ok {
			c.JSON(http.StatusOK, models.NewErrorResponse("No analysis available to save."))
			return
		}

		name := strings.TrimSpace(req.SessionName)
		if name == "" {
			name = "Session " + time.Now().Format("2006-01-02 15:04")
		}

		saved := &models.SavedReport{
			SessionName:                 name,
			CreatedAt:                   time.Now().UTC().Format(time.RFC3339),
			RecordCount:                 analysis.RecordCount,
			BatteryHealthScore:          analysis.BatteryHealthScore,
			RiskLevel:                   analysis.RiskLevel,
			EstimatedDegradationPercent: analysis.EstimatedDegradationPercent,
			Analysis:                    analysis,
			RiskFactors:                 factors,
			AgentReport:                 report,
		}

		id, err := repo.Save(saved)
		if err != nil {
			slog.Error("could not save report", "error", err)
			c.JSON(http.StatusInternalServerError, models.NewErrorResponse("Could not save report."))
			return
		}

		slog.Info("report saved", "report_id", id, "session_name", name)
		c.JSON(http.StatusOK, models.SaveReportResponse{Success: true, ReportID: id})
	}
}

// ListReportsHandler returns saved report summaries.
func ListReportsHandler(repo *storage.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		if repo == nil {
			c.JSON(http.StatusServiceUnavailable, models.NewErrorResponse(storageUnavailable))
			return
		}
		reports, err := repo.List()
		if err != nil {
			slog.Error("could not list reports", "error", err)
			c.JSON(http.StatusInternalServerError, models.NewErrorResponse("Could not list reports."))
			return
		}
		c.JSON(http.StatusOK, models.ListReportsResponse{Success: true, Reports: reports})
	}
}

// GetReportHandler returns a full saved report by id.
func GetReportHandler(repo *storage.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		if repo == nil {
			c.JSON(http.StatusServiceUnavailable, models.NewErrorResponse(storageUnavailable))
			return
		}
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse("Invalid report id."))
			return
		}
		report, err := repo.Get(id)
		if errors.Is(err, storage.ErrNotFound) {
			c.JSON(http.StatusNotFound, models.NewErrorResponse("Report not found."))
			return
		}
		if err != nil {
			slog.Error("could not load report", "report_id", id, "error", err)
			c.JSON(http.StatusInternalServerError, models.NewErrorResponse("Could not load report."))
			return
		}
		c.JSON(http.StatusOK, models.GetReportResponse{Success: true, Report: report})
	}
}

// DeleteReportHandler removes a saved report by id.
func DeleteReportHandler(repo *storage.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		if repo == nil {
			c.JSON(http.StatusServiceUnavailable, models.NewErrorResponse(storageUnavailable))
			return
		}
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.NewErrorResponse("Invalid report id."))
			return
		}
		err = repo.Delete(id)
		if errors.Is(err, storage.ErrNotFound) {
			c.JSON(http.StatusNotFound, models.NewErrorResponse("Report not found."))
			return
		}
		if err != nil {
			slog.Error("could not delete report", "report_id", id, "error", err)
			c.JSON(http.StatusInternalServerError, models.NewErrorResponse("Could not delete report."))
			return
		}

		slog.Info("report deleted", "report_id", id)
		c.JSON(http.StatusOK, models.DeleteReportResponse{Success: true})
	}
}
