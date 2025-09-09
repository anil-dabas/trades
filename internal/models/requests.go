package models

import (
	"trades-service/pkg/validation"
)

// TradeRequest represents the request for getting trades
type TradeRequest struct {
	Symbol string `form:"symbol" binding:"required" validate:"required"`
}

// CandleRequest represents the request for getting candles
type CandleRequest struct {
	Symbol   string `form:"symbol" binding:"required" validate:"required"`
	Interval string `form:"interval"`
}

// Validate validates the request and returns clean error messages
func (r *TradeRequest) Validate() []validation.ValidationError {
	return validation.ValidateStruct(r)
}

// Validate validates the request and returns clean error messages
func (r *CandleRequest) Validate() []validation.ValidationError {
	return validation.ValidateStruct(r)
}
