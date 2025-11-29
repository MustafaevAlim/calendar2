package model

import (
	"time"

	"github.com/google/uuid"
)

type EventInCreate struct {
	UserID           string     `json:"user_id"`
	TextEvent        string     `json:"text_event"`
	DateEvent        time.Time  `json:"date_event"`
	NotificationTime *time.Time `json:"notification_time,omitempty"`
}

type EventInUpdate struct {
	ID               string     `json:"event_id"`
	UserID           string     `json:"user_id"`
	TextEvent        string     `json:"text_event"`
	DateEvent        time.Time  `json:"date_event"`
	NotificationTime *time.Time `json:"notification_time,omitempty"`
}

type EventInDelete struct {
	ID     string `json:"event_id"`
	UserID string `json:"user_id"`
}

type Event struct {
	ID               uuid.UUID  `json:"event_id"`
	UserID           uuid.UUID  `json:"user_id"`
	Sent             *bool      `json:"sent"`
	TextEvent        string     `json:"text_event"`
	NotificationTime *time.Time `json:"notification_time"`
	DateEvent        time.Time  `json:"date_event"`
	CreatedAt        time.Time  `json:"created_at"`
}

type GetEventsRangeRequest struct {
	UserID uuid.UUID
	Range  string
}

type EventSend struct {
	ID               uuid.UUID
	NotificationTime time.Time
}
