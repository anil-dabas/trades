package response

import (
	"context"
	"fmt"
	"time"

	ctxKeys "trades-service/pkg/context"
)

// SuccessJson represents a successful API response
type SuccessJson[T any] struct {
	State        string `json:"state"`
	Data         *T     `json:"data,omitempty"`
	Status       int    `json:"status"`
	ResponseTime string `json:"responseTime"`
	Timestamp    int64  `json:"timestamp"`
}

// NewSuccessJson creates a new success response
func NewSuccessJson[T any](ctx context.Context, data *T, status int) *SuccessJson[T] {
	now := time.Now()
	responseTimeMs := int64(0)

	// Try to get request timestamp from context if available
	if requestTime, ok := ctx.Value(ctxKeys.RequestTimestampKey).(int64); ok {
		responseTimeMs = now.UnixMilli() - requestTime
	}

	return &SuccessJson[T]{
		State:        "SUCCESS",
		Data:         data,
		Status:       status,
		Timestamp:    now.UnixMilli(),
		ResponseTime: fmt.Sprintf("%dms", responseTimeMs),
	}
}
