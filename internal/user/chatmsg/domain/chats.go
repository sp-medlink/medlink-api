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
	DoctorID           string    `json:"doctor_id"`
	AvatarPath         string    `json:"avatar_path"`
	FirstName          string    `json:"first_name"`
	LastName           string    `json:"last_name"`
	DepartmentID       string    `json:"department_id"`
	DepartmentName     string    `json:"department_name"`
	OrganizationID     string    `json:"organization_id"`
	OrganizationName   string    `json:"organization_name"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type GetChatInput struct {
	ChatID string
}

var (
	ErrChatNotFound = herodot.ErrNotFound.WithReason("DATABASE: Message not found")
)
