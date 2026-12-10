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

	logger.Info("server_starting", "addr", cfg.HTTPAddr, "env", cfg.AppEnv)

	router := gin.New()

	router.Use(middleware.RequestLogger(logger), gin.Recovery())

	router.HandleMethodNotAllowed = true

	registerTestRouters(router)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// (1) Перехватываем Ctrl+C и сигнал остановки от Docker.
	//     Без этого процесс умрёт сразу, и остановиться аккуратно мы не успеем.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// (2) Канал: через него горутина сервера сообщит main, что сервер упал.
	errChn := make(chan error, 1)

	// (3) Запускаем сервер в ОТДЕЛЬНОЙ горутине.
	//     ListenAndServe не возвращается, пока сервер работает.
	//     Если запустить его прямо в main, main застрянет здесь навсегда.
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errChn <- err // настоящая авария: сообщаем в main
		}
		// ErrServerClosed означает «нас остановили через Shutdown», молчим
	}()

	// (4) main останавливается на этой строке и ЖДЁТ одного из двух событий.
	select {
	case err := <-errChn: // сервер сам упал (например, порт занят)
		// err := <-errCh	уже мёртв, ListenAndServe вернулся	останавливать нечего: пишем лог и os.Exit(1)
		logger.Error("server failed", "err", err)
		os.Exit(1) //пропускает все defer
	case <-ctx.Done(): // пришёл сигнал: сервер жив, просят остановиться
		// <-ctx.Done()	жив, обслуживает запросы	остановить его самим и сделать это аккуратно
		logger.Info("signal received, shutting down the server")
	}

	// (5) Сюда доходим ТОЛЬКО после сигнала: в первой ветке был os.Exit.
	//     Останавливаем живой сервер аккуратно, даём ему не больше 5 секунд.
	// если передать ему уже отменённый контекст, он сразу сдаётся
	// Поэтому нужен новый контекст со свежим запасом в 5 секунд.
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

	r.GET("/slow", func(ctx *gin.Context) {
		time.Sleep(time.Second * 3)
		ctx.JSON(http.StatusOK, gin.H{"status": "done"})
	})
}
