package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type NotificationsRepository interface {
	List(ctx context.Context, input ListInput) ([]*Notification, error)
	UnreadCount(ctx context.Context, userID string) (int, error)
	MarkRead(ctx context.Context, input MarkReadInput) error
	MarkAllRead(ctx context.Context, userID string) error
}

// swagger:model NotificationInfo
type Notification struct {
	ID        string     `json:"id"`
	UserID    string     `json:"user_id"`
	Kind      string     `json:"kind"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	// JSON-encoded free-form payload. The UI inspects `kind` to decide
	// which fields to read from here.
	Payload   string     `json:"payload"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type ListInput struct {
	UserID     string
	Limit      int
	UnreadOnly bool
}

type MarkReadInput struct {
	UserID         string
	NotificationID string
}

var (
	ErrNotFound = herodot.ErrNotFound.WithReason("DATABASE: Notification not found")
)
