package middleware

import (
	"time"

	"caramelo_core_api/pkg/logger"

	"github.com/gin-gonic/gin"
)

// Logger returns a gin.HandlerFunc (middleware) that logs requests using the global logger
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Process request
		c.Next()

		// Log after request processing
		param := gin.LogFormatterParams{
			Request: c.Request,
			Keys:    c.Keys,
		}

		// Stop timer
		param.TimeStamp = time.Now()
		param.Latency = param.TimeStamp.Sub(start)

		param.ClientIP = c.ClientIP()
		param.Method = c.Request.Method
		param.StatusCode = c.Writer.Status()
		param.ErrorMessage = c.Errors.ByType(gin.ErrorTypePrivate).String()

		param.BodySize = c.Writer.Size()

		if raw != "" {
			path = path + "?" + raw
		}
		param.Path = path

		// Determine log level based on status code
		if param.StatusCode >= 500 {
			logger.Error("HTTP Request",
				"status", param.StatusCode,
				"method", param.Method,
				"path", param.Path,
				"ip", param.ClientIP,
				"latency", param.Latency,
				"error", param.ErrorMessage,
			)
		} else {
			logger.Info("HTTP Request",
				"status", param.StatusCode,
				"method", param.Method,
				"path", param.Path,
				"ip", param.ClientIP,
				"latency", param.Latency,
			)
		}
	}
}
