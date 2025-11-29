package worker

import (
	"context"
	"fmt"
	"time"

	"l4.3/internal/client/db"
	"l4.3/internal/repository"
	"l4.3/pkg/logger"
)

type Archive struct {
	repo      repository.EventRepository
	txManager db.TxManager
}

func NewArchive(
	db repository.EventRepository,
	txManager db.TxManager,
) *Archive {
	return &Archive{
		repo:      db,
		txManager: txManager,
	}
}

func (a *Archive) Clean(ctx context.Context, period time.Duration) {
	ticker := time.NewTicker(period)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			err := a.txManager.ReadCommited(ctx, func(ctx context.Context) error {
				var errTX error
				events, errTX := a.repo.CollectOldEvent(ctx)
				if errTX != nil {
					return errTX
				}

				errTX = a.repo.DeleteList(ctx, events)
				if errTX != nil {
					return errTX
				}

				errTX = a.repo.InsertIntoArchive(ctx, events)
				if errTX != nil {
					return errTX
				}

				return nil

			})
			if err != nil {
				logger.Error(fmt.Sprintf("archive.Clean error: %v", err))
			}

		}
	}
}
