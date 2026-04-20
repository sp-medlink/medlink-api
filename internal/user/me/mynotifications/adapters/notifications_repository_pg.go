package adapters

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/me/mynotifications/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type NotificationsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.NotificationsRepository = (*NotificationsRepositoryPg)(nil)

func NewNotificationsRepositoryPg(pg *pgxpool.Pool) *NotificationsRepositoryPg {
	return &NotificationsRepositoryPg{pg: pg}
}

type row struct {
	ID        string          `db:"id"`
	UserID    string          `db:"user_id"`
	Kind      string          `db:"kind"`
	Title     string          `db:"title"`
	Body      string          `db:"body"`
	Payload   json.RawMessage `db:"payload"`
	ReadAt    *time.Time      `db:"read_at"`
	CreatedAt time.Time       `db:"created_at"`
}

func selectQuery() squirrel.SelectBuilder {
	return pgxhelper.Builder.Select(
		"n.id",
		"n.user_id",
		"n.kind",
		"n.title",
		"n.body",
		"n.payload",
		"n.read_at",
		"n.created_at",
	).From("notifications n")
}

func (r *NotificationsRepositoryPg) List(
	ctx context.Context,
	input domain.ListInput,
) ([]*domain.Notification, error) {
	stmt := selectQuery().Where(squirrel.Eq{"n.user_id": input.UserID})
	if input.UnreadOnly {
		stmt = stmt.Where("n.read_at IS NULL")
	}
	stmt = stmt.OrderBy("n.created_at DESC")
	if input.Limit > 0 {
		stmt = stmt.Limit(uint64(input.Limit))
	}
	rows, err := pgxhelper.NewRL[row](domain.ErrNotFound).GetMany(ctx, r.pg, stmt)
	if err != nil {
		return nil, err
	}
	out := make([]*domain.Notification, 0, len(rows))
	for _, rr := range rows {
		payload := string(rr.Payload)
		if payload == "" {
			payload = "{}"
		}
		out = append(out, &domain.Notification{
			ID:        rr.ID,
			UserID:    rr.UserID,
			Kind:      rr.Kind,
			Title:     rr.Title,
			Body:      rr.Body,
			Payload:   payload,
			ReadAt:    rr.ReadAt,
			CreatedAt: rr.CreatedAt,
		})
	}
	return out, nil
}

func (r *NotificationsRepositoryPg) UnreadCount(
	ctx context.Context,
	userID string,
) (int, error) {
	stmt := pgxhelper.Builder.
		Select("COUNT(*)").
		From("notifications").
		Where(squirrel.Eq{"user_id": userID}).
		Where("read_at IS NULL")
	sql, args, err := stmt.ToSql()
	if err != nil {
		return 0, err
	}
	var n int
	if err := r.pg.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
		if err == pgx.ErrNoRows {
			return 0, nil
		}
		return 0, err
	}
	return n, nil
}

func (r *NotificationsRepositoryPg) MarkRead(
	ctx context.Context,
	input domain.MarkReadInput,
) error {
	stmt := pgxhelper.Builder.
		Update("notifications").
		SetMap(squirrel.Eq{"read_at": time.Now()}).
		Where(squirrel.Eq{
			"id":      input.NotificationID,
			"user_id": input.UserID,
		}).
		Where("read_at IS NULL")
	return pgxhelper.Update(ctx, r.pg, stmt)
}

func (r *NotificationsRepositoryPg) MarkAllRead(
	ctx context.Context,
	userID string,
) error {
	stmt := pgxhelper.Builder.
		Update("notifications").
		SetMap(squirrel.Eq{"read_at": time.Now()}).
		Where(squirrel.Eq{"user_id": userID}).
		Where("read_at IS NULL")
	return pgxhelper.Update(ctx, r.pg, stmt)
}
