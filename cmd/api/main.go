package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/SNVDR/briskdel/internal/config"
)

func main() {
	cfg, err := config.Load()

	logger := newLogger(cfg.AppEnv)

	if err != nil {
		slog.Error("server failed", err.Error())
		os.Exit(1)
	}
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	logger.Info("server starting", "addr", cfg.HTTPAddr, "env", cfg.AppEnv)

	router := gin.New()

	router.Use(gin.Recovery())

	router.HandleMethodNotAllowed = true

	router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	if err := server.ListenAndServe(); err != nil {
		logger.Error("server failed", "err", err)

		os.Exit(1)
	}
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
