package service

import (
	"context"
	"sort"
	"time"

	"trades-service/internal/config"
	"trades-service/internal/models"
	"trades-service/internal/repository"
	appErrors "trades-service/pkg/errors"
)

type CandleService struct {
	tradeRepo repository.TradeRepository
	config    *config.Config
}

func NewCandleService(tradeRepo repository.TradeRepository, cfg *config.Config) *CandleService {
	return &CandleService{
		tradeRepo: tradeRepo,
		config:    cfg,
	}
}

// GetCandles generates candles on-demand from trades for a symbol and interval
func (s *CandleService) GetCandles(ctx context.Context, symbol, interval string) ([]models.CandleResponse, error) {
	// Validate interval using configuration
	if !s.isValidInterval(interval) {
		return nil, appErrors.InvalidInterval(interval)
	}

	// Get all trades for the symbol (use a large limit for candle calculation)
	tradeResponses, err := s.tradeRepo.GetTradesBySymbol(ctx, symbol, 10000)
	if err != nil {
		return nil, err
	}

	if len(tradeResponses) == 0 {
		return []models.CandleResponse{}, nil
	}

	// Convert TradeResponse to Trade for processing
	trades := make([]models.Trade, len(tradeResponses))
	for i, tr := range tradeResponses {
		trades[i] = models.Trade{
			TradeID:   tr.TradeID,
			Symbol:    tr.Symbol,
			Price:     tr.Price,
			Size:      tr.Size,
			Timestamp: tr.Timestamp,
		}
	}

	// Sort trades by timestamp
	sort.Slice(trades, func(i, j int) bool {
		return trades[i].Timestamp < trades[j].Timestamp
	})

	// Group trades by interval and calculate OHLCV
	candles := s.calculateCandles(trades, interval)

	// Convert to response format
	responses := make([]models.CandleResponse, len(candles))
	for i, candle := range candles {
		responses[i] = models.CandleResponse{
			Timestamp: candle.Timestamp,
			Open:      candle.Open,
			High:      candle.High,
			Low:       candle.Low,
			Close:     candle.Close,
			Volume:    candle.Volume,
		}
	}

	return responses, nil
}

// calculateCandles groups trades by interval and calculates OHLCV
func (s *CandleService) calculateCandles(trades []models.Trade, interval string) []models.CandleResponse {
	// Group trades by interval timestamp
	intervalGroups := make(map[int64][]models.Trade)

	for _, trade := range trades {
		intervalTimestamp := calculateIntervalTimestamp(trade.Timestamp, interval, s.config)
		intervalGroups[intervalTimestamp] = append(intervalGroups[intervalTimestamp], trade)
	}

	// Convert map to slice and sort by timestamp
	var candles []models.CandleResponse
	for timestamp, tradesInInterval := range intervalGroups {
		if len(tradesInInterval) == 0 {
			continue
		}

		// Sort trades within the interval by timestamp
		sort.Slice(tradesInInterval, func(i, j int) bool {
			return tradesInInterval[i].Timestamp < tradesInInterval[j].Timestamp
		})

		// Calculate OHLCV
		candle := calculateOHLCV(tradesInInterval, timestamp)
		candles = append(candles, candle)
	}

	// Sort candles by timestamp
	sort.Slice(candles, func(i, j int) bool {
		return candles[i].Timestamp < candles[j].Timestamp
	})

	return candles
}

// calculateOHLCV calculates Open, High, Low, Close, Volume for a group of trades
func calculateOHLCV(trades []models.Trade, intervalTimestamp int64) models.CandleResponse {
	if len(trades) == 0 {
		return models.CandleResponse{}
	}

	// Sort trades by timestamp to ensure correct order
	sort.Slice(trades, func(i, j int) bool {
		return trades[i].Timestamp < trades[j].Timestamp
	})

	open := trades[0].Price
	close := trades[len(trades)-1].Price
	high := trades[0].Price
	low := trades[0].Price
	volume := 0.0

	for _, trade := range trades {
		if trade.Price > high {
			high = trade.Price
		}
		if trade.Price < low {
			low = trade.Price
		}
		volume += trade.Size
	}

	return models.CandleResponse{
		Timestamp: intervalTimestamp,
		Open:      open,
		High:      high,
		Low:       low,
		Close:     close,
		Volume:    volume,
	}
}

// isValidInterval checks if the interval is supported using configuration
func (s *CandleService) isValidInterval(interval string) bool {
	for _, validInterval := range s.config.API.ValidIntervals {
		if interval == validInterval {
			return true
		}
	}
	return false
}

// calculateIntervalTimestamp calculates the timestamp for the given interval
func calculateIntervalTimestamp(tradeTimestamp int64, interval string, config *config.Config) int64 {
	tradeTime := time.Unix(tradeTimestamp/1000, 0)

	// Get interval duration from configuration
	intervalDuration := getIntervalDuration(interval, config)

	// Calculate the start of the interval
	intervalStart := tradeTime.Truncate(intervalDuration)
	return intervalStart.Unix() * 1000
}

// getIntervalDuration returns the time.Duration for a given interval using configuration
func getIntervalDuration(interval string, config *config.Config) time.Duration {
	if durationMinutes, exists := config.Intervals[interval]; exists {
		return time.Duration(durationMinutes) * time.Minute
	}
	// Default to 1 minute if interval not found
	return time.Minute
}
