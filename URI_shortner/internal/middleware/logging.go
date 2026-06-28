package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
)

func Logging() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
	t	method := c.Request.Method

		c.Next()

		status := c.Writer.Status()
		duration := time.Since(start)

		_ = method
		_ = path
		_ = status
		_ = duration
		// Using gin's Recovery handles panics; we keep logging minimal without external deps.
	}
}

