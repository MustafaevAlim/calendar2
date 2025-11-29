package event

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"l4.3/internal/model"
	"l4.3/pkg/logger"
)

func (s *serv) DeleteEvent(ctx context.Context, req *model.EventInDelete) error {
	err := s.repo.DeleteEvent(ctx, req)
	if err != nil {
		logger.Error(fmt.Sprintf("%s.DeleteEvent error: %v", op, err))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrEventNotFound
		}
		return err
	}
	return nil
}
