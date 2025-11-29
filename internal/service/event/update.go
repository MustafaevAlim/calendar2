package event

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"l4.3/internal/model"
	"l4.3/pkg/logger"
)

func (s *serv) UpdateEvent(ctx context.Context, e *model.EventInUpdate) error {
	err := s.repo.UpdateEvent(ctx, e)
	if err != nil {
		logger.Error(fmt.Sprintf("%s.UpdateEvent error: %v", op, err))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrEventNotFound
		}
		return err
	}
	return nil
}
