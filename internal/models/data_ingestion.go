package models

// TradeDataIngestion represents the incoming trade data for ingestion
type TradeDataIngestion struct {
	Symbol    string  `json:"symbol" validate:"required"`
	Price     float64 `json:"price" validate:"required,gt=0"`
	Size      float64 `json:"size" validate:"required,gt=0"`
	Timestamp int64   `json:"timestamp" validate:"required"`
}
