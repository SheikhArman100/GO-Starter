package middleware

import (
	"time"

	"my-project/internal/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// LoggerMiddleware logs details of every HTTP request
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		// Process request
		c.Next()

		end := time.Now()
		latency := end.Sub(start)

		// Meta data
		status := c.Writer.Status()
		method := c.Request.Method
		clientIP := c.ClientIP()
		userAgent := c.Request.UserAgent()

		// Context fields
		fields := []zap.Field{
			zap.String("request_id", c.GetString("requestID")),
			zap.Int("status", status),
			zap.String("method", method),
			zap.String("path", path),
			zap.String("query", query),
			zap.String("ip", clientIP),
			zap.String("user_agent", userAgent),
			zap.Duration("latency", latency),
		}

		// Log errors if any
		if len(c.Errors) > 0 {
			for _, e := range c.Errors.Errors() {
				logger.ErrorLogger.Error("Request Error",
					zap.String("error", e),
					zap.String("path", path),
				)
			}
		}

		// Choose logger level based on status code
		if status >= 500 {
			logger.ErrorLogger.Error("Server Error", fields...)
		} else if status >= 400 {
			logger.AppLogger.Warn("Client Error", fields...)
		} else {
			logger.AppLogger.Info("Incoming Request", fields...)
		}
	}
}
