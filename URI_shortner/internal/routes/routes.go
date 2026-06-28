package routes

import (
	"go-url-shortener/internal/config"
	"go-url-shortener/internal/database"
	"go-url-shortener/internal/handlers"
	"go-url-shortener/internal/middleware"
	"go-url-shortener/internal/services"

	"github.com/gin-gonic/gin"
)

func Register(r *gin.Engine, db *database.Store, cfg config.Config) {
	urlSvc := services.NewURLService(db.URLs)
	urlH := handlers.NewURLHandlers(cfg, urlSvc)

	r.GET("/health", middleware.Health())

	// Redirect route (e.g. BASE_URL/<shortCode>)
	r.GET("/:shortCode", urlH.Redirect)

	api := r.Group("/api/v1")
	{
		api.POST("/shorten", urlH.CreateShortURL)
		api.GET("/urls", urlH.ListAll)
		api.PUT("/urls/:id", urlH.UpdateURL)
		api.DELETE("/urls/:id", urlH.DeleteURL)
	}
}

