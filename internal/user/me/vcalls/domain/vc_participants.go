package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
)

type VCParticipantsRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateVCParticipantInput) error
	GetOne(ctx context.Context, input GetVCParticipantInput) (*VCParticipant, error)
	GetMany(ctx context.Context, tx pgx.Tx, input GetManyVCParticipantsInput) ([]*VCParticipant, error)
	SetLeftAt(ctx context.Context, tx pgx.Tx, input SetVCParticipantLeftAtInput) error
}

type VCParticipant struct {
	CallID   string    `json:"call_id"`
	UserID   string    `json:"user_id"`
	JoinedAt time.Time `json:"joined_at"`
	LeftAt   time.Time `json:"left_at"`
}

type CreateVCParticipantInput struct {
	CallID string
	UserID string
}

type GetVCParticipantInput struct {
	CallID string
	UserID string
}

type GetManyVCParticipantsInput struct {
	CallID         string
	GetActiveUsers bool
}

type SetVCParticipantLeftAtInput struct {
	CallID string
	UserID string
}

var (
	ErrVCParticipantNotFound = herodot.ErrNotFound.WithReason("DATABASE: VCParticipant not found")
)
