package event

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"l4.3/internal/client/db"
	serviceModel "l4.3/internal/model"
	"l4.3/internal/repository"
	"l4.3/internal/repository/event/converter"
	repoModel "l4.3/internal/repository/event/model"
	"l4.3/pkg/logger"
)

type repo struct {
	db db.Client
}

func NewEventRepository(db db.Client) repository.EventRepository {
	return &repo{
		db: db,
	}
}

func (r *repo) CreateEvent(ctx context.Context, e *serviceModel.EventInCreate) (uuid.UUID, error) {
	query := `
		INSERT INTO events(id, user_id, text_event, sent, notification_time, date_event, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	var args []any
	id := uuid.New()
	if e.NotificationTime != nil {
		args = []any{id, e.UserID, e.TextEvent, false, e.NotificationTime, e.DateEvent, time.Now()}

	} else {
		args = []any{id, e.UserID, e.TextEvent, nil, nil, e.DateEvent, time.Now()}

	}

	_, err := r.db.DB().ExecContext(ctx, db.Query{QueryRaw: query}, args...)
	if err != nil {
		return uuid.UUID{}, err
	}

	return id, nil
}

func (r *repo) UpdateEvent(ctx context.Context, e *serviceModel.EventInUpdate) error {
	query := `
		UPDATE events
		SET user_id = $1,
			text_event = $2,
			date_event = $3,
			notification_time = $4
		WHERE id = $5
	`
	args := []any{e.UserID, e.TextEvent, e.DateEvent, e.NotificationTime, e.ID}
	res, err := r.db.DB().ExecContext(ctx, db.Query{QueryRaw: query}, args...)
	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil

}

func (r *repo) DeleteEvent(ctx context.Context, req *serviceModel.EventInDelete) error {
	query := "DELETE FROM events WHERE id = $1 AND user_id = $2"
	_, err := r.db.DB().ExecContext(ctx, db.Query{QueryRaw: query}, req.ID, req.UserID)
	if err != nil {
		return err
	}
	return nil
}

func (r *repo) GetEventsForRange(ctx context.Context, req *serviceModel.GetEventsRangeRequest) ([]*serviceModel.Event, error) {

	var repoEvents []*repoModel.Event

	query := `
		SELECT id, user_id, text_event, sent, notification_time, date_event, created_at
		FROM events
		WHERE date_event BETWEEN $1 AND $2
	`

	var args []any
	switch req.Range {
	case "day":
		args = []any{time.Now(), time.Now().Add(24 * time.Hour)}
	case "week":
		args = []any{time.Now(), time.Now().Add(7 * 24 * time.Hour)}
	case "month":
		args = []any{time.Now(), time.Now().Add(4 * 7 * 24 * time.Hour)}
	}

	err := r.db.DB().ScanAllContext(ctx, &repoEvents, db.Query{QueryRaw: query}, args...)
	if err != nil {
		return nil, err
	}

	return converter.FromRepoList(repoEvents), nil

}

func (r *repo) CollectOldEvent(ctx context.Context) ([]*serviceModel.Event, error) {

	query := `
		SELECT *
		FROM events
		WHERE date_event < NOW();
	`

	var events []*repoModel.Event
	err := r.db.DB().ScanAllContext(ctx, &events, db.Query{QueryRaw: query})
	if err != nil {
		return nil, err
	}
	return converter.FromRepoList(events), nil
}

func (r *repo) DeleteList(ctx context.Context, events []*serviceModel.Event) error {
	batch := &pgx.Batch{}
	query := `
		DELETE FROM events
		WHERE id = $1
	`

	for _, e := range events {
		batch.Queue(query, e.ID)
	}

	res := r.db.DB().SendBatch(ctx, batch)
	defer func() {
		if err := res.Close(); err != nil {
			logger.Error(fmt.Sprintf("close batch error: %v", err))
		}
	}()

	for range len(events) {
		if _, err := res.Exec(); err != nil {
			return err
		}
	}
	return res.Close()
}

func (r *repo) InsertIntoArchive(ctx context.Context, events []*serviceModel.Event) error {
	batch := &pgx.Batch{}
	query := `
		INSERT INTO archive(id, user_id, text_event, date_event, archived_at, created_at)
		VALUES($1, $2, $3, $4, $5, $6)
	`
	for _, e := range events {
		args := []any{e.ID, e.UserID, e.TextEvent, e.DateEvent, time.Now(), e.CreatedAt}
		batch.Queue(query, args...)
	}

	res := r.db.DB().SendBatch(ctx, batch)
	defer func() {
		if err := res.Close(); err != nil {
			logger.Error(fmt.Sprintf("close batch error: %v", err))
		}
	}()

	for range len(events) {
		if _, err := res.Exec(); err != nil {
			return err
		}
	}
	return res.Close()

}

func (r *repo) CollectNotSentEvents(ctx context.Context) ([]*serviceModel.Event, error) {
	query := `
		SELECT *
		FROM events
		WHERE sent = false AND notification_time > NOW()
	`
	var events []*repoModel.Event
	err := r.db.DB().ScanAllContext(ctx, &events, db.Query{QueryRaw: query})
	if err != nil {
		return nil, err
	}
	return converter.FromRepoList(events), nil

}

func (r *repo) SetSentStatus(ctx context.Context, eventID uuid.UUID) error {
	query := `
		UPDATE events
		SET sent = true
		WHERE id = $1
	`

	_, err := r.db.DB().ExecContext(ctx, db.Query{QueryRaw: query}, eventID)
	if err != nil {
		return err
	}
	return nil
}
