package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"

	"trades-service/internal/config"
	"trades-service/internal/models"
	"trades-service/internal/repository"
	appErrors "trades-service/pkg/errors"
)

type CandleService struct {
	tradeRepo    repository.TradeRepository
	redisService *RedisService
	config       *config.Config
}

func NewCandleService(tradeRepo repository.TradeRepository, redisService *RedisService, cfg *config.Config) *CandleService {
	return &CandleService{
		tradeRepo:    tradeRepo,
		redisService: redisService,
		config:       cfg,
	}
}

// GetCandles generates candles on-demand from trades for a symbol and interval
func (s *CandleService) GetCandles(ctx context.Context, symbol, interval string) ([]models.CandleResponse, error) {
	// Validate interval using configuration
	if !s.isValidInterval(interval) {
		return nil, appErrors.InvalidInterval(interval)
	}

	// Calculate time range based on interval and Redis cache duration
	intervalDuration := s.getIntervalDuration(interval)
	redisCacheDuration := time.Duration(s.config.Trading.RedisCacheMinutes) * time.Minute

	// Calculate time range for the request
	now := time.Now()
	startTime := now.Add(-redisCacheDuration)

	var allTrades []models.TradeResponse
	var err error

	// If interval duration is less than Redis cache duration, use Redis only
	if intervalDuration < redisCacheDuration {
		allTrades, err = s.getRecentTradesFromRedis(ctx, symbol, startTime.UnixMilli())
		if err != nil {
			// If Redis fails, fall back to database
			allTrades, err = s.getTradesFromDBWithTimeRange(ctx, symbol, startTime.UnixMilli(), now.UnixMilli())
		}
	} else {
		// If interval duration is greater than Redis cache duration, use both Redis and DB
		var recentTrades, olderTrades []models.TradeResponse
		var wg sync.WaitGroup
		var recentErr, olderErr error

		wg.Add(2)

		// Get recent trades from Redis
		go func() {
			defer wg.Done()
			recentTrades, recentErr = s.getRecentTradesFromRedis(ctx, symbol, startTime.UnixMilli())
		}()

		// Get older trades from database with time range filtering
		go func() {
			defer wg.Done()
			olderTrades, olderErr = s.getTradesFromDBWithTimeRange(ctx, symbol, startTime.UnixMilli(), now.UnixMilli())
		}()

		wg.Wait()

		// Handle errors - if both fail, return error
		if recentErr != nil && olderErr != nil {
			return nil, fmt.Errorf("failed to get trades from both Redis and DB: recent=%v, older=%v", recentErr, olderErr)
		}

		// Combine trades (older first, then recent)
		allTrades = append(olderTrades, recentTrades...)
	}

	if err != nil {
		return nil, err
	}

	if len(allTrades) == 0 {
		return []models.CandleResponse{}, nil
	}

	// Calculate candles with optimized single-pass algorithm
	candles := s.calculateCandlesOptimized(allTrades, interval, startTime.UnixMilli())

	return candles, nil
}

// getRecentTradesFromRedis gets recent trades from Redis within time range
func (s *CandleService) getRecentTradesFromRedis(ctx context.Context, symbol string, startTime int64) ([]models.TradeResponse, error) {
	key := fmt.Sprintf("trades:%s", symbol)

	// Get all trades for this symbol from Redis
	tradeData, err := s.redisService.client.LRange(ctx, key, 0, -1).Result()
	if err != nil {
		return nil, err
	}

	var trades []models.TradeResponse
	for _, data := range tradeData {
		var trade models.TradeResponse
		if err := json.Unmarshal([]byte(data), &trade); err != nil {
			continue // Skip invalid data
		}

		// Only include trades within the time range
		if trade.Timestamp >= startTime {
			trades = append(trades, trade)
		}
	}

	// Trades from Redis are already in chronological order (oldest first)
	return trades, nil
}

// getTradesFromDBWithTimeRange gets trades from database with time range filtering
func (s *CandleService) getTradesFromDBWithTimeRange(ctx context.Context, symbol string, startTime, endTime int64) ([]models.TradeResponse, error) {
	return s.tradeRepo.GetTradesBySymbolAndTimeRange(ctx, symbol, startTime, endTime, 1000)
}

// calculateCandlesOptimized calculates candles with single-pass algorithm and no redundant sorting
func (s *CandleService) calculateCandlesOptimized(trades []models.TradeResponse, interval string, startTime int64) []models.CandleResponse {
	// Create a map to store candles by interval timestamp
	candlesMap := make(map[int64]*models.CandleResponse)

	// Single pass through trades to calculate OHLCV
	for _, trade := range trades {
		intervalTimestamp := s.calculateIntervalTimestamp(trade.Timestamp, interval)

		// Get or create candle for this interval
		candle, exists := candlesMap[intervalTimestamp]
		if !exists {
			candle = &models.CandleResponse{
				Timestamp: intervalTimestamp,
				Open:      trade.Price,
				High:      trade.Price,
				Low:       trade.Price,
				Close:     trade.Price,
				Volume:    0,
			}
			candlesMap[intervalTimestamp] = candle
		}

		// Update OHLCV in single pass
		if trade.Price > candle.High {
			candle.High = trade.Price
		}
		if trade.Price < candle.Low {
			candle.Low = trade.Price
		}
		candle.Close = trade.Price // Last trade in interval becomes close
		candle.Volume += trade.Size
	}

	// Convert map to slice and sort by timestamp
	var candles []models.CandleResponse
	for _, candle := range candlesMap {
		candles = append(candles, *candle)
	}

	// Single sort operation for final candles
	sort.Slice(candles, func(i, j int) bool {
		return candles[i].Timestamp < candles[j].Timestamp
	})

	return candles
}

// calculateIntervalTimestamp calculates the timestamp for the given interval
func (s *CandleService) calculateIntervalTimestamp(tradeTimestamp int64, interval string) int64 {
	tradeTime := time.Unix(tradeTimestamp/1000, 0)
	intervalDuration := s.getIntervalDuration(interval)
	intervalStart := tradeTime.Truncate(intervalDuration)
	return intervalStart.Unix() * 1000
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

// getIntervalDuration returns the time.Duration for a given interval using configuration
func (s *CandleService) getIntervalDuration(interval string) time.Duration {
	if durationMinutes, exists := s.config.Intervals[interval]; exists {
		return time.Duration(durationMinutes) * time.Minute
	}
	// Default to 1 minute if interval not found
	return time.Minute
}
