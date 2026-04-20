// Package notifications provides a small Emitter that any service can
// use to drop in-app notifications onto a user. The reader-facing
// listing/mark-read endpoints live in
// `internal/user/me/mynotifications`.
package notifications

import (
	"context"
	"encoding/json"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

// Kinds. Keep in sync with the frontend's union of notification.kind.
const (
	KindApptCreated      = "appt.created"
	KindApptConfirmed    = "appt.confirmed"
	KindApptCompleted    = "appt.completed"
	KindApptCancelled    = "appt.cancelled"
	KindApptNoShow       = "appt.no_show"
)

type Emitter interface {
	// Emit drops a single notification. `payload` is JSON-encoded; pass
	// `nil` to store the empty object. Failures are returned — callers
	// decide whether to propagate or swallow (usually swallow; a
	// dropped notification must not fail the main operation).
	Emit(ctx context.Context, input EmitInput) error
	// EmitTx is the same as Emit but runs inside a caller-supplied
	// transaction, so the notification commits atomically with the
	// domain write that spawned it.
	EmitTx(ctx context.Context, tx pgx.Tx, input EmitInput) error
}

type EmitInput struct {
	UserID  string
	Kind    string
	Title   string
	Body    string
	Payload map[string]any
}

type PgEmitter struct {
	pg *pgxpool.Pool
}

var _ Emitter = (*PgEmitter)(nil)

func NewPgEmitter(pg *pgxpool.Pool) *PgEmitter {
	return &PgEmitter{pg: pg}
}

func (e *PgEmitter) Emit(ctx context.Context, input EmitInput) error {
	stmt, err := buildInsert(input)
	if err != nil {
		return err
	}
	return pgxhelper.Create(ctx, e.pg, stmt)
}

func (e *PgEmitter) EmitTx(
	ctx context.Context,
	tx pgx.Tx,
	input EmitInput,
) error {
	stmt, err := buildInsert(input)
	if err != nil {
		return err
	}
	sql, args, err := stmt.ToSql()
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, sql, args...)
	return err
}

func buildInsert(input EmitInput) (squirrel.InsertBuilder, error) {
	var payload []byte
	if input.Payload != nil {
		b, err := json.Marshal(input.Payload)
		if err != nil {
			return squirrel.InsertBuilder{}, err
		}
		payload = b
	} else {
		payload = []byte(`{}`)
	}
	return pgxhelper.Builder.Insert("notifications").SetMap(squirrel.Eq{
		"user_id": input.UserID,
		"kind":    input.Kind,
		"title":   input.Title,
		"body":    input.Body,
		"payload": payload,
	}), nil
}
