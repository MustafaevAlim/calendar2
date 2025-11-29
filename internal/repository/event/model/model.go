package model

import (
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID               uuid.UUID  `db:"id"`
	UserID           uuid.UUID  `db:"user_id"`
	Sent             *bool      `db:"sent"`
	TextEvent        string     `db:"text_event"`
	NotificationTime *time.Time `db:"notification_time"`
	DateEvent        time.Time  `db:"date_event"`
	CreatedAt        time.Time  `db:"created_at"`
}
