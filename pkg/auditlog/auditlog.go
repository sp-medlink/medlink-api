// Package auditlog is a small recorder for admin-side mutations.
//
// Usage:
//
//	r := auditlog.NewRecorder(pgPool)
//	r.Record(ctx, auditlog.Entry{
//	    ActorID:    actor.ID,
//	    Action:     "doctor_verification.approve",
//	    TargetType: "doctor",
//	    TargetID:   doctor.ID,
//	    Payload:    map[string]any{"previous_status": "pending"},
//	})
//
// The recorder writes best-effort — failures are logged, never
// propagated. Losing an audit line shouldn't cascade into a 500 on
// the user-facing mutation that triggered it.
package auditlog

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

// Entry is the single-row payload written to `audit_logs`.
type Entry struct {
	ActorID    string         // UUID. "" is allowed (SET NULL in DB).
	Action     string         // e.g. "doctor_verification.approve".
	TargetType string         // e.g. "doctor", "organization".
	TargetID   string         // UUID. "" → stored as NULL.
	Payload    map[string]any // Serialised to jsonb; nil → empty object.
}

type Recorder interface {
	Record(ctx context.Context, entry Entry)
}

// pgRecorder writes to the `audit_logs` table. It never returns an
// error from Record — failures are logged so the caller's happy path
// stays clean.
type pgRecorder struct {
	pg     *pgxpool.Pool
	logger *slog.Logger
}

func NewRecorder(pg *pgxpool.Pool, logger *slog.Logger) Recorder {
	if logger == nil {
		logger = slog.Default()
	}
	return &pgRecorder{pg: pg, logger: logger}
}

func (r *pgRecorder) Record(ctx context.Context, entry Entry) {
	payload := entry.Payload
	if payload == nil {
		payload = map[string]any{}
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		r.logger.Warn("audit: payload marshal failed",
			"error", err,
			"action", entry.Action,
		)
		payloadJSON = []byte("{}")
	}

	setMap := squirrel.Eq{
		"action":      entry.Action,
		"target_type": entry.TargetType,
		"payload":     string(payloadJSON),
		"created_at":  time.Now(),
	}
	if entry.ActorID != "" {
		setMap["actor_id"] = entry.ActorID
	}
	if entry.TargetID != "" {
		setMap["target_id"] = entry.TargetID
	}

	stmt := pgxhelper.Builder.
		Insert("audit_logs").
		SetMap(setMap)

	if err := pgxhelper.Create(ctx, r.pg, stmt); err != nil {
		r.logger.Warn("audit: insert failed",
			"error", err,
			"action", entry.Action,
			"target_type", entry.TargetType,
			"target_id", entry.TargetID,
		)
	}
}

// Noop recorder is useful for tests and for wiring modules that
// haven't been passed a real recorder yet.
type noopRecorder struct{}

func (noopRecorder) Record(context.Context, Entry) {}

// Noop returns a Recorder that discards entries.
func Noop() Recorder { return noopRecorder{} }
