package dto

import "time"

type StockRequestDTO struct {
	RoomID        string
	UserID        string
	Symbol        string
	RequestedAt   time.Time
	CorrelationID string // opcional
}
