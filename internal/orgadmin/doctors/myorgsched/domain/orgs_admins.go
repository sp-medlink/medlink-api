package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type OrgsAdminsRepository interface {
	GetOne(ctx context.Context, input GetOrgAdminInput) (*OrgAdmin, error)
}

type OrgAdmin struct {
	OrganizationID string    `json:"organization_id"`
	AdminUserID    string    `json:"admin_user_id"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type GetOrgAdminInput struct {
	OrganizationID string
	AdminID        string
}

var (
	ErrOrgAdminNotFound = herodot.ErrNotFound.WithReason("DATABASE: OrgAdmin not found")
)
