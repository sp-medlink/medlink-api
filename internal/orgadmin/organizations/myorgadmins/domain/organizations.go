package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type OrganizationsRepository interface {
	GetOne(ctx context.Context, input GetOrganizationInput) (*Organization, error)
}

type Organization struct {
	ID           string    `json:"id"`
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

type GetOrganizationInput struct {
	OrganizationID string
}

var (
	ErrOrgNotFound = herodot.ErrNotFound.WithReason("DATABASE: Organization not found")
	ErrOrgInactive = herodot.ErrConflict.WithReason("ORG-ADMIN: Organization status is inactive")
)
