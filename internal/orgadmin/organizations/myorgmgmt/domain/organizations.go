package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
)

type OrganizationsRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateOrganizationInput) (string, error)
	GetOne(ctx context.Context, input GetOrganizationInput) (*Organization, error)
	GetMany(ctx context.Context, input GetManyOrganizationsInput) ([]*Organization, error)
	Update(ctx context.Context, input UpdateOrganizationInput) error
	Delete(ctx context.Context, input DeleteOrganizationInput) error
	UpdateStatus(ctx context.Context, tx pgx.Tx, input SetOrganizationStatusInput) error
}

// swagger:model OrganizationInfoForOrgAdmin
type Organization struct {
	ID           string    `json:"id"`
	AdminsID     []string  `json:"admins_id"`
	AvatarPath   string    `json:"avatar_path"`
	Name         string    `json:"name"`
	UIN          string    `json:"uin"`
	Address      string    `json:"address"`
	PhoneNumber  string    `json:"phone_number"`
	LaunchDate   time.Time `json:"launch_date"`
	WorkingHours string    `json:"working_hours"`
	Rating       float64   `json:"rating"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateOrganizationInput struct {
	AvatarPath   string
	Name         string
	UIN          string
	Address      string
	PhoneNumber  string
	LaunchDate   string
	WorkingHours string
}

type GetOrganizationInput struct {
	OrganizationID string
}

type GetManyOrganizationsInput struct {
	AdminID string
}

type UpdateOrganizationInput struct {
	OrganizationID string
	AvatarPath     string
	Name           string
	UIN            string
	Address        string
	PhoneNumber    string
	LaunchDate     string
	WorkingHours   string
}

type DeleteOrganizationInput struct {
	OrganizationID string
}

type SetOrganizationStatusInput struct {
	OrganizationID string
	IsActive       bool
}

var (
	ErrOrgExists   = herodot.ErrConflict.WithReason("DATABASE: Organization exists")
	ErrOrgNotFound = herodot.ErrNotFound.WithReason("DATABASE: Organization not found")
)
