package dto

import (
	"time"

	"github.com/google/uuid"
)

type SubscriptionDTO struct {
	ServiceName string    `json:"service_name" validate:"required"`
	Amount      int       `json:"amount" validate:"required"`
	UserID      uuid.UUID `json:"user_id" validate:"required"`
	DateStart   string    `json:"date_start" validate:"required"`
	DateEnd     string    `json:"date_end" validate:"required"`
}

type SubscriptionResponseDTO struct {
	ID      any    `json:"id"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type GetSubscriptionResponseDTO struct {
	ID          int64      `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	ServiceName string     `json:"service_name"`
	Price       int        `json:"amount"`
	DateStart   time.Time  `json:"date_start"`
	DateEnd     *time.Time `json:"date_end"`
}

type UpdateSubscriptionRequestDTO struct {
	UserID      uuid.UUID `json:"user_id" validate:"required"`
	ServiceName string    `json:"service_name" validate:"required"`
	Price       int       `json:"amount" validate:"required"`
	DateStart   string    `json:"date_start" validate:"required"`
	DateEnd     *string   `json:"date_end" validate:"required"`
}
