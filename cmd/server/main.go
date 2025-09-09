package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"trades-service/internal/config"
	"trades-service/internal/database"
	"trades-service/internal/mock"
	"trades-service/internal/routes"
	"trades-service/internal/services"
	appErrors "trades-service/pkg/errors"
	"trades-service/pkg/utils"
)

func main() {

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Run migrations first
	if err := database.RunMigrations(cfg); err != nil {
		migrationErr := appErrors.MigrationError(err.Error())
		log.Fatalf("Failed to run migrations: %v", migrationErr)
	}

	// Initialize database
	db, sqlDB, err := database.InitDatabase(cfg)
	if err != nil {
		dbErr := appErrors.InternalError("Failed to initialize database")
		log.Fatalf("Failed to initialize database: %v", dbErr)
	}
	defer utils.CloseDB(sqlDB)

	// Initialize Redis
	redisClient, err := database.InitRedis(cfg)
	if err != nil {
		redisErr := appErrors.InternalError("Failed to initialize Redis")
		log.Fatalf("Failed to initialize Redis: %v", redisErr)
	}
	defer utils.CloseRedis(redisClient)

	// Initialize services
	appServices := services.InitServices(db, sqlDB, redisClient, cfg)

	// Setup routes
	router := routes.SetupRoutes(appServices.TradeHandler, appServices.CandleHandler)

	// Load mock data if enabled
	if cfg.DataIngestion.MockDataEnabled {
		if err := mock.LoadMockData(context.Background(), appServices.DataIngestionService, cfg); err != nil {
			log.Printf("Warning: Failed to load mock data: %v", err)
		}
	}

	// Start mock data stream in background
	if cfg.DataIngestion.MockDataEnabled {
		// Start mock data streams for all configured symbols
		for i, symbol := range cfg.DataIngestion.Symbols {
			// Use different intervals for each symbol to create variety
			interval := time.Duration(5+i*2) * time.Second
			go appServices.DataIngestionService.StartMockDataStream(context.Background(), symbol, interval)
		}
	}

	// Start server
	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on port %d", cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for the interrupt signal to gracefully shut down the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Give outstanding requests 30 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}
