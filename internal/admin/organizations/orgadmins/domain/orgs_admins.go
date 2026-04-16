package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type OrgAdminsRepository interface {
	GetMany(ctx context.Context, input GetManyOrgAdminsInput) ([]*OrgAdmin, error)
}

// swagger:model OrgAdminInfoForAdmin
type OrgAdmin struct {
	OrganizationID  string    `json:"organization_id"`
	AdminUserID     string    `json:"admin_user_id"`
	AdminAvatarPath string    `json:"admin_avatar_path"`
	AdminFirstName  string    `json:"admin_first_name"`
	AdminLastName   string    `json:"admin_last_name"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type GetManyOrgAdminsInput struct {
	OrganizationID string
}

var (
	ErrOrgAdminNotFound = herodot.ErrNotFound.WithReason("DATABASE: OrgAdmin not found")
)
