package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

func RequestLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {

		startTime := time.Now()

		ctx.Next()
		status := ctx.Writer.Status()
		var slogLevel slog.Level

		switch {
		case status >= 500:
			slogLevel = slog.LevelError
		case status >= 400:
			slogLevel = slog.LevelWarn
		default:
			slogLevel = slog.LevelInfo
		}
		elapsed := time.Since(startTime)
		logger.Log(
			ctx.Request.Context(),
			slogLevel,
			"http_request",
			"method", ctx.Request.Method,
			"path", ctx.Request.URL.Path,
			"client_ip", ctx.ClientIP(),
			"response_status", status,
			"execution_time", elapsed,
		)
	}
}
