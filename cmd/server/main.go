package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"caramelo_core_api/internal/app"
	"caramelo_core_api/internal/infra/database/mongo"
	"caramelo_core_api/internal/interfaces/http/router"
	"caramelo_core_api/pkg/logger"

	// _ "caramelo_core_api/docs" // Import generated docs
)

// @title Caramelo Core API
// @version 1.0
// @description Core Business Logic Service for Caramelo Project
// @host localhost:8081
// @BasePath /api/v1
func main() {
	// 1. Load Configuration
	cfg, err := app.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// 2. Setup Logger
	logger.Setup(logger.Config{
		Level:  cfg.Logger.Level,
		Format: cfg.Logger.Format,
	})
	logger.Info("Starting Caramelo Core API", "env", cfg.Environment)

	// 3. Connect to Database
	db := mongo.NewMongoDatabase(cfg.Database)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.Connect(ctx); err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := db.Disconnect(context.Background()); err != nil {
			logger.Error("failed to disconnect database", "error", err)
		}
	}()
	logger.Info("Connected to MongoDB", "uri", cfg.Database.URI)

	// 4. Setup Router
	r := router.Setup(cfg, db)

	// 5. Start Server
	srv := &http.Server{
		Addr:    ":" + cfg.HTTP.Port,
		Handler: r,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("failed to listen", "error", err)
			os.Exit(1)
		}
	}()

	logger.Info("Server started", "port", cfg.HTTP.Port)

	// 6. Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down server...")

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", "error", err)
	}

	logger.Info("Server exited properly")
}
