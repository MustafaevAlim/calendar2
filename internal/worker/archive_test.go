package worker

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"

	"l4.3/internal/client/db"
	"l4.3/internal/mocks"
	"l4.3/internal/model"
)

func TestArchive_Clean(t *testing.T) {
	oldEvents := []*model.Event{
		{TextEvent: "old event 1"},
		{TextEvent: "old event 2"},
	}

	tests := []struct {
		name    string
		prepare func(repo *mocks.MockEventRepository, tx *mocks.MockTxManager)
	}{
		{
			name: "Success cleanup cycle",
			prepare: func(repo *mocks.MockEventRepository, tx *mocks.MockTxManager) {
				tx.On("ReadCommited", mock.Anything, mock.Anything).
					Return(func(ctx context.Context, f db.Handler) error {
						return f(ctx)
					}).Maybe()

				repo.On("CollectOldEvent", mock.Anything).Return(oldEvents, nil).Maybe()

				repo.On("DeleteList", mock.Anything, oldEvents).Return(nil).Maybe()

				repo.On("InsertIntoArchive", mock.Anything, oldEvents).Return(nil).Maybe()
			},
		},
		{
			name: "Error on CollectOldEvent",
			prepare: func(repo *mocks.MockEventRepository, tx *mocks.MockTxManager) {
				tx.On("ReadCommited", mock.Anything, mock.Anything).
					Return(func(ctx context.Context, f db.Handler) error {
						return f(ctx)
					}).Maybe()

				repo.On("CollectOldEvent", mock.Anything).Return(nil, errors.New("db error")).Maybe()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := mocks.NewMockEventRepository(t)
			tx := mocks.NewMockTxManager(t)

			if tt.prepare != nil {
				tt.prepare(repo, tx)
			}

			archive := NewArchive(repo, tx)

			ctx, cancel := context.WithCancel(context.Background())

			go archive.Clean(ctx, 10*time.Millisecond)

			time.Sleep(50 * time.Millisecond)

			cancel()

			time.Sleep(10 * time.Millisecond)
		})
	}
}
