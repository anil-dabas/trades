package service

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"trades-service/internal/config"
	"trades-service/internal/models"
)

type DataIngestionService struct {
	tradeService *TradeService
	config       *config.Config
}

func NewDataIngestionService(tradeService *TradeService, cfg *config.Config) *DataIngestionService {
	return &DataIngestionService{
		tradeService: tradeService,
		config:       cfg,
	}
}

// GenerateMockData generates random mock trade data
func (s *DataIngestionService) GenerateMockData(ctx context.Context, symbol string, count int) error {
	rand.Seed(time.Now().UnixNano())

	basePrice := s.config.Trading.MockDataBasePrice
	priceVariation := s.config.Trading.MockDataPriceVariation

	for i := 0; i < count; i++ {
		// Generate random price around base price
		price := basePrice + (rand.Float64()-0.5)*priceVariation

		// Generate random size
		size := rand.Float64() * s.config.Trading.MockDataMaxSize

		// Generate timestamp (last N hours)
		hoursBack := s.config.Trading.MockDataHoursBack
		timestamp := time.Now().UnixMilli() - int64(rand.Intn(hoursBack*60*60*1000))

		trade := &models.TradeDataIngestion{
			Symbol:    symbol,
			Price:     price,
			Size:      size,
			Timestamp: timestamp,
		}

		if err := s.tradeService.InsertTrade(ctx, trade); err != nil {
			fmt.Printf("Failed to insert mock trade: %v\n", err)
			continue
		}

	}

	return nil
}

// StartMockDataStream starts a continuous stream of mock data
func (s *DataIngestionService) StartMockDataStream(ctx context.Context, symbol string, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Generate a single random trade
			if err := s.GenerateMockData(ctx, symbol, 1); err != nil {
				fmt.Printf("Failed to generate mock data: %v\n", err)
			}
		}
	}
}
