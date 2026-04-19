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
	ID                   string    `json:"id"`
	UserID               string    `json:"user_id"`
	DoctorDepartmentID   string    `json:"doctor_department_id"`
	DoctorUserID         string    `json:"doctor_user_id"`
	DoctorAvatarPath     string    `json:"doctor_avatar_path"`
	DoctorFirstName      string    `json:"doctor_first_name"`
	DoctorLastName       string    `json:"doctor_last_name"`
	LastMessageCreatedAt time.Time `json:"last_message_created_at"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type GetChatInput struct {
	ChatID string
}

var (
	ErrChatNotFound = herodot.ErrNotFound.WithReason("DATABASE: Chat not found")
)
