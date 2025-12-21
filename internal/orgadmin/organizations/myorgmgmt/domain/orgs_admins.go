package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
)

type OrgsAdminsRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateOrgAdminInput) error
	GetOne(ctx context.Context, input GetOrgAdminInput) (*OrgAdmin, error)
}

type OrgAdmin struct {
	OrganizationID string    `json:"organization_id"`
	AdminUserID    string    `json:"admin_user_id"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type CreateOrgAdminInput struct {
	OrganizationID string
	AdminID        string
}

type GetOrgAdminInput struct {
	OrganizationID string
	AdminID        string
}

var (
	ErrOrgAdminNotFound = herodot.ErrNotFound.WithReason("DATABASE: OrgAdmin not found")
)
