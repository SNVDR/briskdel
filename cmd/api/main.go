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

	"github.com/SNVDR/briskdel/internal/business"
	"github.com/SNVDR/briskdel/internal/config"
	"github.com/SNVDR/briskdel/internal/middleware"
	"github.com/SNVDR/briskdel/internal/postgres"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config failed", "err", err)
		os.Exit(1)
	}

	logger := newLogger(cfg.AppEnv)

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	logger.Info("server_starting", "addr", cfg.HTTPAddr, "env", cfg.AppEnv)

	startupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	pool, err := postgres.NewPool(startupCtx, cfg.DatabaseURL)
	cancel()

	if err != nil {
		logger.Error("pgx pool failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	logger.Info("database connected")

	businessesRepository := business.NewRepository(pool)

	router := gin.New()

	router.Use(middleware.RequestLogger(logger), gin.Recovery())

	router.HandleMethodNotAllowed = true

	registerTestRouters(router)

	router.GET("/businesses", func(ctx *gin.Context) {
		businesses, err := businessesRepository.List(ctx.Request.Context())
		if err != nil {
			logger.Error(err.Error())
		}

		logger.Info("Businesses", "count", len(businesses))
	})

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// (1) Interrupt SIGINT SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// (2) Communication between goroutines
	errChn := make(chan error, 1)

	// (3) Start the server
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errChn <- err
		}
		// ErrServerClosed - stopped by Shutdown
	}()

	// (4) main wait events
	select {
	case err := <-errChn:
		logger.Error("server failed", "err", err)
		os.Exit(1)
	case <-ctx.Done():
		logger.Info("signal received, shutting down the server")
	}

	// (5) Only after case <-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown failed", "err", err)
	}

	logger.Info("server stopped")
}

func newLogger(appEnv string) *slog.Logger {
	var logger *slog.Logger

	if appEnv == "production" {
		opts := &slog.HandlerOptions{
			AddSource: true,
		}
		logger = slog.New(slog.NewJSONHandler(os.Stdout, opts))
	} else {
		opts := &slog.HandlerOptions{
			AddSource: true,
			Level:     slog.LevelDebug,
		}
		logger = slog.New(slog.NewTextHandler(os.Stdout, opts))
	}

	return logger
}

func registerTestRouters(r *gin.Engine) {
	r.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

}
