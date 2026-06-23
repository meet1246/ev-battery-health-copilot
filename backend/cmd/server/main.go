// Command server is the entrypoint for the EV Battery Health Copilot backend.
//
// It loads configuration, builds the HTTP router, and runs the server with
// graceful shutdown so in-flight requests are drained on exit.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/api"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/config"
	"github.com/meetbrahmbhatt/ev-battery-health-copilot/backend/internal/storage"
)

// shutdownTimeout bounds how long we wait for active connections to drain.
const shutdownTimeout = 10 * time.Second

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg := config.Load()

	// Release mode keeps startup output clean. Override with GIN_MODE=debug.
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Open the report database. On failure the server still runs; report
	// endpoints respond with a clear "storage unavailable" error.
	repo, err := storage.Open(cfg.DatabasePath)
	if err != nil {
		slog.Error("report storage unavailable; saved reports are disabled", "error", err)
	} else {
		slog.Info("report storage ready", "path", cfg.DatabasePath)
	}
	defer repo.Close() // nil-safe when storage failed to open

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           api.NewRouter(cfg, repo),
		ReadHeaderTimeout: 10 * time.Second,
	}

	// Run the server in a goroutine so main can wait for shutdown signals.
	go func() {
		slog.Info("starting server",
			"service", config.ServiceName,
			"version", config.Version,
			"port", cfg.Port,
			"frontend_origin", cfg.FrontendOrigin,
		)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server failed to start — is the port already in use?", "port", cfg.Port, "error", err)
			os.Exit(1)
		}
	}()

	// Block until an interrupt (Ctrl+C) or terminate signal arrives.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	slog.Info("shutdown signal received, draining connections")

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}

	slog.Info("server stopped cleanly")
}
