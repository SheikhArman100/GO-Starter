package middleware

import (
	"fmt"
	"my-project/internal/logger"
	"my-project/internal/response"
	"net/http"
	"runtime/debug"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	HeaderXRequestID = "X-Request-ID"
	ContextRequestID = "requestID"
)

// RequestID returns a middleware that injects a request ID into the context of each
// request. A 'X-Request-ID' header is also added to the response.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := c.GetHeader(HeaderXRequestID)
		if rid == "" {
			rid = uuid.New().String()
		}
		c.Set(ContextRequestID, rid)
		c.Writer.Header().Set(HeaderXRequestID, rid)
		c.Next()
	}
}

// RealIP is a middleware that sets the RemoteAddr from the X-Forwarded-For or X-Real-IP header.
func RealIP() gin.HandlerFunc {
	return func(c *gin.Context) {
		if xrip := c.GetHeader("X-Real-IP"); xrip != "" {
			c.Request.RemoteAddr = xrip
		} else if xff := c.GetHeader("X-Forwarded-For"); xff != "" {
			i := strings.Index(xff, ",")
			if i == -1 {
				c.Request.RemoteAddr = strings.TrimSpace(xff)
			} else {
				c.Request.RemoteAddr = strings.TrimSpace(xff[:i])
			}
		}
		c.Next()
	}
}

// Recoverer is a middleware that recovers from panics, logs the panic (and a backtrace),
// and returns a HTTP 500 (Internal Server Error) status if possible.
func Recoverer() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				stack := debug.Stack()

				// Log the panic
				logger.ErrorLogger.Error("Panic Recovered",
					zap.Any("error", err),
					zap.String("stack", string(stack)),
					zap.String("path", c.Request.URL.Path),
					zap.String("method", c.Request.Method),
				)

				// If the response has not been written yet, send a 500 error
				if !c.Writer.Written() {
					response.ApiError(c, http.StatusInternalServerError, fmt.Sprintf("Internal Server Error: %v", err))
				}

				c.Abort()
			}
		}()
		c.Next()
	}
}
