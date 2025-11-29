package event

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"l4.3/internal/model"
	"l4.3/pkg/logger"
)

func (s *serv) CreateEvent(ctx context.Context, e *model.EventInCreate) error {

	err := validate(e)
	if err != nil {
		logger.Error(fmt.Sprintf("%s.CreateEvent error: %v", op, err))

		return err
	}

	id, err := s.repo.CreateEvent(ctx, e)
	if err != nil {
		logger.Error(fmt.Sprintf("%s.CreateEvent error: %v", op, err))

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return ErrEventExist
			}
		}
		return err
	}

	if e.NotificationTime != nil {
		s.eventsCh <- &model.EventSend{
			ID:               id,
			NotificationTime: *e.NotificationTime,
		}
	}

	return nil

}

func validate(e *model.EventInCreate) error {
	if e.DateEvent.Before(time.Now()) {
		return ErrBadDateEvent
	}

	if e.NotificationTime != nil {
		if e.NotificationTime.Before(time.Now()) || e.NotificationTime.After(e.DateEvent) {
			return ErrBadNotificationTime
		}
	}

	return nil
}
