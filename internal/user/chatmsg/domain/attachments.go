package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
)

type AttachmentsRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateMessageAttachmentInput) error
	GetMany(ctx context.Context, input GetManyMessageAttachmentsInput) ([]*MessageAttachment, error)
}

// swagger:model
type MessageAttachment struct {
	ID        string    `json:"id"`
	MessageID string    `json:"message_id"`
	FilePath  string    `json:"file_path"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateMessageAttachmentInput struct {
	MessageID string
	FilePaths []string
}

type GetManyMessageAttachmentsInput struct {
	MessageID string
}

var (
	ErrMsgAttachNotFound = herodot.ErrNotFound.WithReason("DATABASE: MessageAttachment not found")
)
