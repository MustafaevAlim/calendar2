package repository

import (
	"context"

	"github.com/google/uuid"

	"l4.3/internal/model"
)

type EventRepository interface {
	CreateEvent(ctx context.Context, e *model.EventInCreate) (uuid.UUID, error)
	UpdateEvent(ctx context.Context, e *model.EventInUpdate) error
	DeleteEvent(ctx context.Context, req *model.EventInDelete) error
	GetEventsForRange(ctx context.Context, req *model.GetEventsRangeRequest) ([]*model.Event, error)

	CollectOldEvent(ctx context.Context) ([]*model.Event, error)
	DeleteList(ctx context.Context, events []*model.Event) error
	InsertIntoArchive(ctx context.Context, events []*model.Event) error
	SetSentStatus(ctx context.Context, eventID uuid.UUID) error
	CollectNotSentEvents(ctx context.Context) ([]*model.Event, error)
}
