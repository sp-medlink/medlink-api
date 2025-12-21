package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type OrgAdminsRepository interface {
	Create(ctx context.Context, input CreateOrgAdminInput) error
	GetOne(ctx context.Context, input GetOrgAdminInput) (*OrgAdmin, error)
	GetMany(ctx context.Context, input GetManyOrgAdminsInput) ([]*OrgAdmin, error)
	Delete(ctx context.Context, input DeleteOrgAdminInput) error
}

// swagger:model OrgAdminInfoForOrgAdmin
type OrgAdmin struct {
	OrganizationID  string    `json:"organization_id"`
	AdminUserID     string    `json:"admin_user_id"`
	AdminAvatarPath string    `json:"admin_avatar_path"`
	AdminFirstName  string    `json:"admin_first_name"`
	AdminLastName   string    `json:"admin_last_name"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type CreateOrgAdminInput struct {
	OrganizationID string
	UserID         string
}

type GetManyOrgAdminsInput struct {
	OrganizationID string
}

type GetOrgAdminInput struct {
	OrganizationID string
	AdminID        string
}

type DeleteOrgAdminInput struct {
	OrganizationID string
	AdminID        string
}

var (
	ErrOrgAdminExists   = herodot.ErrConflict.WithReason("DATABASE: OrgAdmin exists")
	ErrOrgAdminNotFound = herodot.ErrNotFound.WithReason("DATABASE: OrgAdmin not found")
)
