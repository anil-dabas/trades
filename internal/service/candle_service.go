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
	if err := s.validateRequest(symbol, interval); err != nil {
		return nil, err
	}

	trades, err := s.fetchTradesForCandles(ctx, symbol, interval)
	if err != nil {
		return nil, err
	}

	if len(trades) == 0 {
		return []models.CandleResponse{}, nil
	}

	return s.calculateCandles(trades, interval), nil
}

// validateRequest validates the symbol and interval parameters
func (s *CandleService) validateRequest(symbol, interval string) error {
	if symbol == "" {
		return fmt.Errorf("symbol cannot be empty")
	}
	if !s.isValidInterval(interval) {
		return appErrors.InvalidInterval(interval)
	}
	return nil
}

// fetchTradesForCandles fetches trades using the optimal strategy based on interval
func (s *CandleService) fetchTradesForCandles(ctx context.Context, symbol, interval string) ([]models.TradeResponse, error) {
	intervalDuration := s.getIntervalDuration(interval)
	redisCacheDuration := time.Duration(s.config.Trading.RedisCacheMinutes) * time.Minute
	now := time.Now()
	startTime := now.Add(-redisCacheDuration)

	// Use Redis only for intervals shorter than cache duration
	if intervalDuration < redisCacheDuration {
		return s.fetchTradesFromRedis(ctx, symbol, startTime.UnixMilli())
	}

	// Use Redis + DB for longer intervals
	return s.fetchTradesFromRedisAndDB(ctx, symbol, startTime.UnixMilli(), now.UnixMilli())
}

// fetchTradesFromRedis gets trades from Redis with fallback to DB
func (s *CandleService) fetchTradesFromRedis(ctx context.Context, symbol string, startTime int64) ([]models.TradeResponse, error) {
	trades, err := s.getRecentTradesFromRedis(ctx, symbol, startTime)
	if err != nil {
		// Fallback to database if Redis fails
		return s.getTradesFromDBWithTimeRange(ctx, symbol, startTime, time.Now().UnixMilli())
	}
	return trades, nil
}

// fetchTradesFromRedisAndDB gets trades from both Redis and DB in parallel
func (s *CandleService) fetchTradesFromRedisAndDB(ctx context.Context, symbol string, startTime, endTime int64) ([]models.TradeResponse, error) {
	var recentTrades, olderTrades []models.TradeResponse
	var wg sync.WaitGroup
	var recentErr, olderErr error

	wg.Add(2)

	// Fetch recent trades from Redis
	go func() {
		defer wg.Done()
		recentTrades, recentErr = s.getRecentTradesFromRedis(ctx, symbol, startTime)
	}()

	// Fetch older trades from database
	go func() {
		defer wg.Done()
		olderTrades, olderErr = s.getTradesFromDBWithTimeRange(ctx, symbol, startTime, endTime)
	}()

	wg.Wait()

	// Handle errors - if both fail, return error
	if recentErr != nil && olderErr != nil {
		return nil, fmt.Errorf("failed to get trades from both Redis and DB: recent=%v, older=%v", recentErr, olderErr)
	}

	// Combine trades (older first, then recent)
	return append(olderTrades, recentTrades...), nil
}

// getRecentTradesFromRedis gets recent trades from Redis within time range
func (s *CandleService) getRecentTradesFromRedis(ctx context.Context, symbol string, startTime int64) ([]models.TradeResponse, error) {
	key := fmt.Sprintf("trades:%s", symbol)
	tradeData, err := s.redisService.client.LRange(ctx, key, 0, -1).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get trades from Redis: %w", err)
	}

	var trades []models.TradeResponse
	for _, data := range tradeData {
		var trade models.TradeResponse
		if err := json.Unmarshal([]byte(data), &trade); err != nil {
			continue // Skip invalid data
		}
		if trade.Timestamp >= startTime {
			trades = append(trades, trade)
		}
	}

	return trades, nil
}

// getTradesFromDBWithTimeRange gets trades from database with time range filtering
func (s *CandleService) getTradesFromDBWithTimeRange(ctx context.Context, symbol string, startTime, endTime int64) ([]models.TradeResponse, error) {
	return s.tradeRepo.GetTradesBySymbolAndTimeRange(ctx, symbol, startTime, endTime, 1000)
}

// calculateCandles calculates candles with single-pass algorithm and no redundant sorting
func (s *CandleService) calculateCandles(trades []models.TradeResponse, interval string) []models.CandleResponse {
	candlesMap := s.buildCandlesMap(trades, interval)
	return s.convertCandlesMapToSlice(candlesMap)
}

// buildCandlesMap creates a map of candles by interval timestamp using single-pass algorithm
func (s *CandleService) buildCandlesMap(trades []models.TradeResponse, interval string) map[int64]*models.CandleResponse {
	candlesMap := make(map[int64]*models.CandleResponse)

	for _, trade := range trades {
		intervalTimestamp := s.calculateIntervalTimestamp(trade.Timestamp, interval)
		candle := s.getOrCreateCandle(candlesMap, intervalTimestamp, trade.Price)
		s.updateCandleOHLCV(candle, trade.Price, trade.Size)
	}

	return candlesMap
}

// getOrCreateCandle gets existing candle or creates new one for the interval
func (s *CandleService) getOrCreateCandle(candlesMap map[int64]*models.CandleResponse, timestamp int64, price float64) *models.CandleResponse {
	if candle, exists := candlesMap[timestamp]; exists {
		return candle
	}

	candle := &models.CandleResponse{
		Timestamp: timestamp,
		Open:      price,
		High:      price,
		Low:       price,
		Close:     price,
		Volume:    0,
	}
	candlesMap[timestamp] = candle
	return candle
}

// updateCandleOHLCV updates the OHLCV values for a candle
func (s *CandleService) updateCandleOHLCV(candle *models.CandleResponse, price, size float64) {
	if price > candle.High {
		candle.High = price
	}
	if price < candle.Low {
		candle.Low = price
	}
	candle.Close = price // Last trade in interval becomes close
	candle.Volume += size
}

// convertCandlesMapToSlice converts candles map to sorted slice
func (s *CandleService) convertCandlesMapToSlice(candlesMap map[int64]*models.CandleResponse) []models.CandleResponse {
	candles := make([]models.CandleResponse, 0, len(candlesMap))
	for _, candle := range candlesMap {
		candles = append(candles, *candle)
	}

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
	return time.Minute // Default to 1 minute
}
