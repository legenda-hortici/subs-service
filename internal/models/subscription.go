package models

import (
	"time"

	"github.com/google/uuid"
)

type Subscription struct {
	ID          int64
	UserID      uuid.UUID
	ServiceName string
	Price       int
	DateStart   time.Time
	DateEnd     *time.Time
}
