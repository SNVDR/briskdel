package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/SNVDR/briskdel/internal/config"
	"github.com/SNVDR/briskdel/internal/middleware"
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

	logger.Info("server starting", "addr", cfg.HTTPAddr, "env", cfg.AppEnv)

	router := gin.New()

	router.Use(middleware.RequestLogger(logger), gin.Recovery())

	router.HandleMethodNotAllowed = true

	router.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	router.GET("/panic", func(ctx *gin.Context) {
		panic("test")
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
