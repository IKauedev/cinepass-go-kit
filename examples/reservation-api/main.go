package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cineplus/cinepass-go-kit/pkg/config"
	"github.com/cineplus/cinepass-go-kit/pkg/errors"
	"github.com/cineplus/cinepass-go-kit/pkg/health"
	"github.com/cineplus/cinepass-go-kit/pkg/httputil"
	"github.com/cineplus/cinepass-go-kit/pkg/logger"
	"github.com/cineplus/cinepass-go-kit/pkg/middleware"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()

	log := logger.MustNew(cfg.LogLevel)
	defer log.Sync()

	mux := http.NewServeMux()

	// Health check endpoint
	mux.Handle("GET /health", health.Handler(
		health.Check{
			Name: "self",
			Fn:   func() error { return nil },
		},
	))

	// Example: create reservation endpoint
	mux.HandleFunc("POST /reservations", func(w http.ResponseWriter, r *http.Request) {
		// Simulate a domain error
		if r.Header.Get("X-Idempotency-Key") == "" {
			httputil.Error(w, http.StatusBadRequest, errors.BadRequest("MISSING_IDEMPOTENCY_KEY", "X-Idempotency-Key header is required").Error())
			return
		}

		httputil.JSON(w, http.StatusCreated, map[string]string{
			"id":     "res_123",
			"status": "confirmed",
		})
	})

	// Apply middlewares
	handler := middleware.Recover(log)(
		middleware.RequestLogger(log)(mux),
	)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info("server started", zap.Int("port", cfg.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("shutdown error", zap.Error(err))
	}
}
