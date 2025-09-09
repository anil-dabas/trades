package service

import (
	"context"
	"encoding/json"
	"fmt"

	"trades-service/internal/models"

	"github.com/redis/go-redis/v9"
)

type RedisService struct {
	client *redis.Client
}

func NewRedisService(client *redis.Client) *RedisService {
	return &RedisService{
		client: client,
	}
}

// PublishTrade publishes a trade to Redis pub/sub for real-time updates
func (s *RedisService) PublishTrade(ctx context.Context, trade *models.Trade) error {
	channel := fmt.Sprintf("trades:%s", trade.Symbol)

	data, err := json.Marshal(trade)
	if err != nil {
		return fmt.Errorf("failed to marshal trade for publishing: %w", err)
	}

	return s.client.Publish(ctx, channel, data).Err()
}
