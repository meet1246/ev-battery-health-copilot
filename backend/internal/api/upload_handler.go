package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/models"
)

// maxUploadBytes caps the accepted upload size. Telemetry CSVs are small; this
// guards against accidental or abusive large uploads. Shared by the upload and
// analyze handlers (see parseUploadedCSV in analyze_handler.go).
const maxUploadBytes = 5 << 20 // 5 MiB

// UploadHandler accepts a multipart CSV upload (form field "file"), parses and
// validates the telemetry, and returns the parsed records or row-level
// validation errors.
func UploadHandler(c *gin.Context) {
	records, ok := parseUploadedCSV(c)
	if !ok {
		return // parseUploadedCSV already wrote the error/validation response
	}

	c.JSON(http.StatusOK, models.UploadResponse{
		Success:          true,
		RecordCount:      len(records),
		Records:          records,
		ValidationErrors: []models.ValidationError{},
	})
}
