package event

import (
	"l4.3/internal/client/db"
	"l4.3/internal/model"
	"l4.3/internal/repository"
	"l4.3/internal/service"
)

const op = "service.EventService"

type serv struct {
	repo      repository.EventRepository
	txManager db.TxManager
	eventsCh  chan *model.EventSend
}

func NewEventService(
	repo repository.EventRepository,
	txManager db.TxManager,
	eventsCh chan *model.EventSend,
) service.EventService {
	return &serv{
		repo:      repo,
		txManager: txManager,
		eventsCh:  eventsCh,
	}
}
