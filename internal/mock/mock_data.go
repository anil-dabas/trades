package mock

import (
	"context"
	"fmt"
	"log"

	"trades-service/internal/config"
	"trades-service/internal/service"
)

// LoadMockData generates and loads initial mock data
func LoadMockData(ctx context.Context, dataIngestionService *service.DataIngestionService, cfg *config.Config) error {
	// Generate initial mock data
	log.Println("Generating initial mock data...")

	symbols := cfg.DataIngestion.Symbols
	count := cfg.DataIngestion.MockDataCount

	log.Printf("Generating %d mock trades for symbols: %v", count, symbols)

	for _, symbol := range symbols {
		if err := dataIngestionService.GenerateMockData(ctx, symbol, count); err != nil {
			return fmt.Errorf("failed to generate mock data for %s: %w", symbol, err)
		}
	}

	log.Println("Mock data generation completed successfully")
	return nil
}
