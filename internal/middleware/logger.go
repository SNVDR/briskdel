package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

func RequestLogger(logger *slog.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {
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
		// код ДО обработчика: запрос пришёл
		//метод, путь, статус ответа, длительность, IP клиента;
		startTime := time.Now()
		ctx.Next() // здесь выполняются следующие middleware и сам обработчик
		// код ПОСЛЕ: ответ уже сформирован, статус известен
		elapsed := time.Since(startTime)

		logger.Log(
			ctx,
			slogLevel,
			"http_request",
			"method", ctx.Request.Method,
			"path", ctx.Request.URL.Path,
			"client_ip", ctx.ClientIP(),
			"response_status", ctx.Writer.Status(),
			"execution_time", elapsed,
		)
	}
}
