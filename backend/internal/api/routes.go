package api

import (
	"github.com/gin-gonic/gin"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/agent"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/config"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/middleware"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/storage"
)

// NewRouter builds the Gin engine with all middleware and routes registered.
// repo may be nil if the database failed to initialize; report endpoints then
// respond with a clear "storage unavailable" error instead of crashing.
func NewRouter(cfg *config.Config, repo *storage.Repository) *gin.Engine {
	router := gin.New()

	// Cap buffered multipart memory; oversized files are rejected in the handler.
	router.MaxMultipartMemory = 5 << 20 // 5 MiB

	// Core middleware: request logging, panic recovery, and CORS.
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.CORS(cfg.FrontendOrigin))

	// The agent explains analyses; it uses OpenAI when a key is set, else a mock.
	llmAgent := agent.New(cfg)
	// Latest analysis is kept in memory so /api/ask can answer questions about it.
	analysisCtx := newAnalysisContext()

	// Versioned API surface.
	apiGroup := router.Group("/api")
	{
		apiGroup.GET("/health", HealthHandler)
		apiGroup.POST("/upload", UploadHandler)
		apiGroup.POST("/analyze", AnalyzeHandler(llmAgent, analysisCtx))
		apiGroup.POST("/compare", CompareHandler())
		apiGroup.POST("/ask", AskHandler(llmAgent, analysisCtx))

		apiGroup.POST("/reports", SaveReportHandler(repo, analysisCtx))
		apiGroup.GET("/reports", ListReportsHandler(repo))
		apiGroup.GET("/reports/:id", GetReportHandler(repo))
		apiGroup.DELETE("/reports/:id", DeleteReportHandler(repo))
	}

	return router
}
