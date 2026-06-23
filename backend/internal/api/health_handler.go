// Package api wires HTTP routes to their handlers.
package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/config"
)

// HealthResponse is the JSON payload returned by the health endpoint.
type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
	Version string `json:"version"`
}

// HealthHandler reports that the API is up. It is intentionally dependency-free
// so it doubles as a lightweight liveness probe.
func HealthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, HealthResponse{
		Status:  "ok",
		Service: config.ServiceName,
		Version: config.Version,
	})
}
