package services

import (
	"database/sql"

	"trades-service/internal/config"
	"trades-service/internal/handler"
	"trades-service/internal/repository"
	"trades-service/internal/service"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// Services holds all application services
type Services struct {
	TradeHandler         *handler.TradeHandler
	CandleHandler        *handler.CandleHandler
	DataIngestionService *service.DataIngestionService
}

// InitServices initializes all application services
func InitServices(db *gorm.DB, sqlDB *sql.DB, redisClient *redis.Client, cfg *config.Config) *Services {
	// Initialize repository
	repo := repository.NewRepository(db, sqlDB)

	// Initialize services
	redisService := service.NewRedisService(redisClient)
	tradeService := service.NewTradeService(repo, redisService, cfg)
	candleService := service.NewCandleService(repo, redisService, cfg)
	dataIngestionService := service.NewDataIngestionService(tradeService, cfg)

	// Initialize handlers
	tradeHandler := handler.NewTradeHandler(tradeService)
	candleHandler := handler.NewCandleHandler(candleService, cfg)

	return &Services{
		TradeHandler:         tradeHandler,
		CandleHandler:        candleHandler,
		DataIngestionService: dataIngestionService,
	}
}
