package middleware

import (
	"log/slog"
	"net/http"

	"github.com/gabrielAnFran/pos-billing-service/internal/presentation/dto"
	"github.com/gin-gonic/gin"
)

func Recovery() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(gin.DefaultWriter, func(c *gin.Context, recovered any) {
		slog.Error("panic recovered", "error", recovered, "path", c.Request.URL.Path)
		dto.WriteProblem(c, http.StatusInternalServerError, "internal-error", "Internal Server Error", "unexpected error processing request")
	})
}

func Logging() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		slog.Info("request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"correlation_id", GetCorrelationID(c),
		)
	}
}
