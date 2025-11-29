package event

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"l4.3/internal/mocks"
	"l4.3/internal/model"
)

func TestServ_CreateEvent(t *testing.T) {
	type fields struct {
		repo *mocks.MockEventRepository
	}
	type args struct {
		ctx context.Context
		e   *model.EventInCreate
	}

	futureTime := time.Now().Add(24 * time.Hour)
	notifyTime := time.Now().Add(12 * time.Hour)
	pastTime := time.Now().Add(-24 * time.Hour)

	validEvent := &model.EventInCreate{
		UserID:           uuid.New().String(),
		TextEvent:        "Test Event",
		DateEvent:        futureTime,
		NotificationTime: &notifyTime,
	}

	pgErrDuplicate := &pgconn.PgError{Code: "23505"}

	tests := []struct {
		name      string
		prepare   func(f *fields)
		args      args
		wantErr   error
		wantEvent bool
	}{
		{
			name: "Success with notification",
			prepare: func(f *fields) {
				f.repo.On("CreateEvent", mock.Anything, validEvent).
					Return(uuid.New(), nil)
			},
			args: args{
				ctx: context.Background(),
				e:   validEvent,
			},
			wantErr:   nil,
			wantEvent: true,
		},
		{
			name: "Validation Error: Date in past",
			prepare: func(f *fields) {
			},
			args: args{
				ctx: context.Background(),
				e: &model.EventInCreate{
					DateEvent: pastTime,
				},
			},
			wantErr:   ErrBadDateEvent,
			wantEvent: false,
		},
		{
			name: "Validation Error: Notification after Event Date",
			prepare: func(f *fields) {
			},
			args: args{
				ctx: context.Background(),
				e: &model.EventInCreate{
					DateEvent:        futureTime,
					NotificationTime: func() *time.Time { t := futureTime.Add(time.Second); return &t }(),
				},
			},
			wantErr:   ErrBadNotificationTime,
			wantEvent: false,
		},
		{
			name: "Repository Error: Duplicate",
			prepare: func(f *fields) {
				f.repo.On("CreateEvent", mock.Anything, validEvent).
					Return(uuid.Nil, pgErrDuplicate)
			},
			args: args{
				ctx: context.Background(),
				e:   validEvent,
			},
			wantErr:   ErrEventExist,
			wantEvent: false,
		},
		{
			name: "Repository Error: Generic",
			prepare: func(f *fields) {
				f.repo.On("CreateEvent", mock.Anything, validEvent).
					Return(uuid.Nil, errors.New("db error"))
			},
			args: args{
				ctx: context.Background(),
				e:   validEvent,
			},
			wantErr:   errors.New("db error"),
			wantEvent: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repoMock := mocks.NewMockEventRepository(t)

			f := fields{
				repo: repoMock,
			}
			if tt.prepare != nil {
				tt.prepare(&f)
			}

			eventsCh := make(chan *model.EventSend, 1)
			s := NewEventService(f.repo, nil, eventsCh)

			err := s.CreateEvent(tt.args.ctx, tt.args.e)

			if tt.wantErr != nil {
				assert.Error(t, err)
				if tt.wantErr == ErrEventExist || tt.wantErr == ErrBadDateEvent || tt.wantErr == ErrBadNotificationTime {
					assert.Equal(t, tt.wantErr, err)
				} else {
					assert.Contains(t, err.Error(), tt.wantErr.Error())
				}
			} else {
				assert.NoError(t, err)
			}

			if tt.wantEvent {
				select {
				case e := <-eventsCh:
					assert.NotNil(t, e)
					assert.Equal(t, *tt.args.e.NotificationTime, e.NotificationTime)
				case <-time.After(100 * time.Millisecond):
					t.Error("expected event in channel, but got none")
				}
			} else {
				select {
				case <-eventsCh:
					t.Error("did not expect event in channel")
				default:
				}
			}
		})
	}
}

func TestServ_GetEventsRange(t *testing.T) {
	type fields struct {
		repo *mocks.MockEventRepository
	}
	type args struct {
		ctx context.Context
		req *model.GetEventsRangeRequest
	}

	validReq := &model.GetEventsRangeRequest{
		UserID: uuid.New(),
		Range:  "day",
	}

	mockEvents := []*model.Event{
		{ID: uuid.New(), TextEvent: "e1"},
	}

	tests := []struct {
		name    string
		prepare func(f *fields)
		args    args
		want    []*model.Event
		wantErr error
	}{
		{
			name: "Success",
			prepare: func(f *fields) {
				f.repo.On("GetEventsForRange", mock.Anything, validReq).
					Return(mockEvents, nil)
			},
			args: args{
				ctx: context.Background(),
				req: validReq,
			},
			want:    mockEvents,
			wantErr: nil,
		},
		{
			name: "Invalid Range",
			prepare: func(f *fields) {
			},
			args: args{
				ctx: context.Background(),
				req: &model.GetEventsRangeRequest{Range: "year"},
			},
			want:    nil,
			wantErr: ErrInvalidRange,
		},
		{
			name: "Repo Error: No Rows (Not Found)",
			prepare: func(f *fields) {
				f.repo.On("GetEventsForRange", mock.Anything, validReq).
					Return(nil, pgx.ErrNoRows)
			},
			args: args{
				ctx: context.Background(),
				req: validReq,
			},
			want:    nil,
			wantErr: ErrEventNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repoMock := mocks.NewMockEventRepository(t)
			f := fields{repo: repoMock}
			if tt.prepare != nil {
				tt.prepare(&f)
			}

			s := NewEventService(f.repo, nil, nil)

			got, err := s.GetEventsRange(tt.args.ctx, tt.args.req)

			if tt.wantErr != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.wantErr, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.want, got)
			}
		})
	}
}

func TestServ_DeleteEvent(t *testing.T) {
	type fields struct {
		repo *mocks.MockEventRepository
	}
	req := &model.EventInDelete{ID: "1", UserID: "2"}

	tests := []struct {
		name    string
		prepare func(f *fields)
		wantErr error
	}{
		{
			name: "Success",
			prepare: func(f *fields) {
				f.repo.On("DeleteEvent", mock.Anything, req).Return(nil)
			},
			wantErr: nil,
		},
		{
			name: "Not Found",
			prepare: func(f *fields) {
				f.repo.On("DeleteEvent", mock.Anything, req).Return(pgx.ErrNoRows)
			},
			wantErr: ErrEventNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repoMock := mocks.NewMockEventRepository(t)
			f := fields{repo: repoMock}
			if tt.prepare != nil {
				tt.prepare(&f)
			}

			s := NewEventService(f.repo, nil, nil)
			err := s.DeleteEvent(context.Background(), req)

			if tt.wantErr != nil {
				assert.Equal(t, tt.wantErr, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestServ_UpdateEvent(t *testing.T) {
	type fields struct {
		repo *mocks.MockEventRepository
	}
	updReq := &model.EventInUpdate{ID: "1"}

	tests := []struct {
		name    string
		prepare func(f *fields)
		wantErr error
	}{
		{
			name: "Success",
			prepare: func(f *fields) {
				f.repo.On("UpdateEvent", mock.Anything, updReq).Return(nil)
			},
			wantErr: nil,
		},
		{
			name: "Not Found",
			prepare: func(f *fields) {
				f.repo.On("UpdateEvent", mock.Anything, updReq).Return(pgx.ErrNoRows)
			},
			wantErr: ErrEventNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repoMock := mocks.NewMockEventRepository(t)
			f := fields{repo: repoMock}
			if tt.prepare != nil {
				tt.prepare(&f)
			}

			s := NewEventService(f.repo, nil, nil)
			err := s.UpdateEvent(context.Background(), updReq)

			if tt.wantErr != nil {
				assert.Equal(t, tt.wantErr, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
