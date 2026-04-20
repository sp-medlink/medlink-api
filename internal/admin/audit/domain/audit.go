package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type AuditLogsRepository interface {
	GetMany(ctx context.Context, input GetManyInput) ([]*Entry, error)
}

// swagger:model AuditLogEntry
type Entry struct {
	ID         string    `json:"id"`
	ActorID    *string   `json:"actor_id"`
	Action     string    `json:"action"`
	TargetType string    `json:"target_type"`
	TargetID   *string   `json:"target_id"`
	PayloadRaw string    `json:"payload"` // raw jsonb string; frontend parses.
	CreatedAt  time.Time `json:"created_at"`
}

type GetManyInput struct {
	Limit    int
	Action   string
	ActorID  string
}

var (
	ErrEntryNotFound = herodot.ErrNotFound.WithReason("DATABASE: Audit entry not found")
)
