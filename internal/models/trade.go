package models

import (
	"time"
)

type Trade struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	TradeID   string    `gorm:"column:trade_id;type:uuid;uniqueIndex;not null;default:uuid_generate_v4()" json:"trade_id"`
	Symbol    string    `gorm:"column:symbol;type:varchar(50);not null;index" json:"symbol" validate:"required"`
	Price     float64   `gorm:"column:price;type:decimal(20,8);not null" json:"price" validate:"required,gt=0"`
	Size      float64   `gorm:"column:size;type:decimal(20,8);not null" json:"size" validate:"required,gt=0"`
	Timestamp int64     `gorm:"column:timestamp;type:bigint;not null;index" json:"timestamp" validate:"required"`
	CreatedAt time.Time `gorm:"column:created_at;type:timestamp with time zone;default:now()" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:timestamp with time zone;default:now()" json:"updated_at"`
}

func (Trade) TableName() string {
	return "trades"
}

// TradeResponse represents the API response for trades
type TradeResponse struct {
	TradeID   string  `json:"trade_id"`
	Symbol    string  `json:"symbol"`
	Price     float64 `json:"price"`
	Size      float64 `json:"size"`
	Timestamp int64   `json:"timestamp"`
}

// CandleResponse represents the API response for candles
type CandleResponse struct {
	Timestamp int64   `json:"timestamp"`
	Open      float64 `json:"open"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Close     float64 `json:"close"`
	Volume    float64 `json:"volume"`
}
