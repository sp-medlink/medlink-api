package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type ChatsRepository interface {
	Create(ctx context.Context, input CreateChatInput) (string, error)
	GetOne(ctx context.Context, input GetChatInput) (*Chat, error)
	GetMany(ctx context.Context, input GetManyChatsInput) ([]*Chat, error)
	Delete(ctx context.Context, input DeleteChatInput) error
}

// swagger:model ChatInfoForUser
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

type CreateChatInput struct {
	UserID             string
	DoctorDepartmentID string
}

type GetChatInput struct {
	ChatID string
}

type GetManyChatsInput struct {
	UserID  string
	OrderBy string
}

type DeleteChatInput struct {
	ChatID string
}

var (
	ErrChatExists   = herodot.ErrConflict.WithReason("DATABASE: Message exists")
	ErrChatNotFound = herodot.ErrNotFound.WithReason("DATABASE: Message not found")
)
