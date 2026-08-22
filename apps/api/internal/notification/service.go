package notification

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/prelovedpk/preloved/apps/api/internal/pg"
	"github.com/prelovedpk/preloved/apps/api/internal/store"
)

type Service struct {
	db     *pg.DB
	broker Broker
}

func NewService(db *pg.DB, broker Broker) *Service {
	return &Service{db: db, broker: broker}
}

// CreateWithin participates in the caller's transaction; call Publish only after commit.
func (s *Service) CreateWithin(ctx context.Context, q *store.Queries, draft Draft) (Item, error) {
	row, err := q.InsertNotification(ctx, store.InsertNotificationParams{
		RecipientUserID: draft.RecipientUserID,
		Kind:            string(draft.Kind), Title: draft.Title, Body: draft.Body,
		ResourceKind: string(draft.ResourceKind), ResourceID: draft.ResourceID,
		Destination:      draft.Destination,
		DeduplicationKey: draft.DedupeKey,
	})
	if err != nil {
		return Item{}, err
	}
	return itemFrom(row), nil
}

func (s *Service) Publish(items ...Item) {
	for _, item := range items {
		s.broker.Publish(item)
	}
}

func (s *Service) Subscribe(userID uuid.UUID) (<-chan LiveEvent, func()) {
	return s.broker.Subscribe(userID)
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, limit int32) ([]Item, error) {
	if limit < 1 || limit > 100 {
		limit = 30
	}
	rows, err := s.db.Read().ListNotifications(ctx, store.ListNotificationsParams{RecipientUserID: userID, PageLimit: limit})
	if err != nil {
		return nil, err
	}
	items := make([]Item, 0, len(rows))
	for _, row := range rows {
		items = append(items, itemFrom(row))
	}
	return items, nil
}

func (s *Service) UnreadCount(ctx context.Context, userID uuid.UUID) (int64, error) {
	return s.db.Read().CountUnreadNotifications(ctx, userID)
}

func (s *Service) MarkRead(ctx context.Context, userID, id uuid.UUID, now time.Time) (Item, error) {
	var row store.Notification
	err := s.db.Write(ctx, func(q *store.Queries) error {
		var updateErr error
		row, updateErr = q.MarkNotificationRead(ctx, store.MarkNotificationReadParams{
			ReadAt: pgtype.Timestamptz{Time: now, Valid: true}, ID: id, RecipientUserID: userID,
		})
		return updateErr
	})
	if pg.IsNotFound(err) {
		return Item{}, ErrNotFound
	}
	item := itemFrom(row)
	if err == nil {
		s.broker.Publish(item)
	}
	return item, err
}

func (s *Service) MarkAllRead(ctx context.Context, userID uuid.UUID, now time.Time) error {
	err := s.db.Write(ctx, func(q *store.Queries) error {
		return q.MarkAllNotificationsRead(ctx, store.MarkAllNotificationsReadParams{
			ReadAt: pgtype.Timestamptz{Time: now, Valid: true}, RecipientUserID: userID,
		})
	})
	if err == nil {
		s.broker.Sync(userID)
	}
	return err
}

func itemFrom(row store.Notification) Item {
	var readAt *time.Time
	if row.ReadAt.Valid {
		value := row.ReadAt.Time
		readAt = &value
	}
	return Item{
		ID: row.ID, RecipientUserID: row.RecipientUserID, Kind: Kind(row.Kind),
		Title: row.Title, Body: row.Body, ResourceKind: ResourceKind(row.ResourceKind),
		ResourceID: row.ResourceID, Destination: row.Destination, ReadAt: readAt, CreatedAt: row.CreatedAt.Time,
	}
}
