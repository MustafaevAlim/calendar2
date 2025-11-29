package service

import (
	"context"

	"l4.3/internal/model"
)

type EventService interface {
	UpdateEvent(ctx context.Context, e *model.EventInUpdate) error
	GetEventsRange(ctx context.Context, req *model.GetEventsRangeRequest) ([]*model.Event, error)
	DeleteEvent(ctx context.Context, req *model.EventInDelete) error
	CreateEvent(ctx context.Context, e *model.EventInCreate) error
}
