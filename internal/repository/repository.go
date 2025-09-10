package repository

import (
	"context"
	"database/sql"
	"fmt"

	"trades-service/internal/models"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB, sqlDB *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

// TradeRepository interface
type TradeRepository interface {
	GetTradesBySymbol(ctx context.Context, symbol string, limit int) ([]models.TradeResponse, error)
	GetTradesBySymbolAndTimeRange(ctx context.Context, symbol string, startTime, endTime int64, limit int) ([]models.TradeResponse, error)
	InsertTrade(ctx context.Context, trade *models.Trade) error
}

// GetTradesBySymbol TradeRepository implementation
func (r *Repository) GetTradesBySymbol(ctx context.Context, symbol string, limit int) ([]models.TradeResponse, error) {
	var trades []models.Trade

	err := r.db.WithContext(ctx).
		Where("symbol = ? AND trade_id IN (SELECT trade_id FROM trades WHERE symbol = ? ORDER BY timestamp DESC LIMIT ?)",
			symbol, symbol, limit).
		Order("timestamp ASC").
		Find(&trades).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get trades by symbol: %w", err)
	}

	var result []models.TradeResponse
	for _, trade := range trades {
		result = append(result, models.TradeResponse{
			TradeID:   trade.TradeID,
			Symbol:    trade.Symbol,
			Price:     trade.Price,
			Size:      trade.Size,
			Timestamp: trade.Timestamp,
		})
	}

	return result, nil
}

// GetTradesBySymbolAndTimeRange gets trades by symbol within a specific time range
func (r *Repository) GetTradesBySymbolAndTimeRange(ctx context.Context, symbol string, startTime, endTime int64, limit int) ([]models.TradeResponse, error) {
	var trades []models.Trade

	err := r.db.WithContext(ctx).
		Where("symbol = ? AND timestamp >= ? AND timestamp <= ?", symbol, startTime, endTime).
		Order("timestamp ASC").
		Limit(limit).
		Find(&trades).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get trades by symbol and time range: %w", err)
	}

	var result []models.TradeResponse
	for _, trade := range trades {
		result = append(result, models.TradeResponse{
			TradeID:   trade.TradeID,
			Symbol:    trade.Symbol,
			Price:     trade.Price,
			Size:      trade.Size,
			Timestamp: trade.Timestamp,
		})
	}

	return result, nil
}

func (r *Repository) InsertTrade(ctx context.Context, trade *models.Trade) error {
	err := r.db.WithContext(ctx).Create(trade).Error
	if err != nil {
		return fmt.Errorf("failed to insert trade: %w", err)
	}
	return nil
}
