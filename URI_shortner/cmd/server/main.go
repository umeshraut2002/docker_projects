package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-url-shortener/internal/config"
	"go-url-shortener/internal/database"
	"go-url-shortener/internal/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := database.New(cfg.Database)
	if err != nil {
		log.Fatalf("failed to init database: %v", err)
	}
	defer func() {
		_ = database.Close(db)
	}()

	gin.SetMode(cfg.AppEnv.GinMode)
	router := gin.New()

	router.Use(gin.Recovery())
	router.Use(routes.RequestIDMiddleware())
	router.Use(routes.LoggingMiddleware())
	router.Use(routes.ErrorMiddleware())

	routes.Register(router, db, cfg)

	server := &http.Server{
		Addr:           cfg.Address(),
		Handler:        router,
		ReadTimeout:    15 * time.Second,
		WriteTimeout:   15 * time.Second,
		IdleTimeout:    60 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("listening on %s", cfg.Address())
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-quit
	log.Printf("shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
		_ = server.Close()
	}
}

