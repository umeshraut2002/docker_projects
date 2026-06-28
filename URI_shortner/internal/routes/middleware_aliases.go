package routes

import (
	"go-url-shortener/internal/middleware"

	"github.com/gin-gonic/gin"
)

// Thin aliases so main.go can keep stable imports.
func RequestIDMiddleware() gin.HandlerFunc { return middleware.RequestID() }
func LoggingMiddleware() gin.HandlerFunc  { return middleware.Logging() }
func ErrorMiddleware() gin.HandlerFunc    { return middleware.ErrorHandler() }

