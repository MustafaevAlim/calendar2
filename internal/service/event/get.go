package event

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"l4.3/internal/model"
	"l4.3/pkg/logger"
)

func (s *serv) GetEventsRange(ctx context.Context, req *model.GetEventsRangeRequest) ([]*model.Event, error) {

	if err := validateGetRequest(req); err != nil {
		return nil, err
	}
	list, err := s.repo.GetEventsForRange(ctx, req)
	if err != nil {
		logger.Error(fmt.Sprintf("%s.GetEventsRange error: %v", op, err))
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrEventNotFound
		}
		return nil, err
	}
	return list, nil
}

func validateGetRequest(req *model.GetEventsRangeRequest) error {
	if !slices.Contains([]string{"day", "week", "month"}, req.Range) {
		return ErrInvalidRange
	}
	return nil
}
