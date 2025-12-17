package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type ChatsRepository interface {
	GetOne(ctx context.Context, input GetChatInput) (*Chat, error)
}

type Chat struct {
	ID                 string    `json:"id"`
	UserID             string    `json:"user_id"`
	DoctorDepartmentID string    `json:"doctor_department_id"`
	DoctorUserID       string    `json:"doctor_user_id"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type GetChatInput struct {
	ChatID string
}

var (
	ErrChatNotFound = herodot.ErrNotFound.WithReason("DATABASE: Chat not found")
)
