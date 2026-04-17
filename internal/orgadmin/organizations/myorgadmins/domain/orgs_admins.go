package domain

import (
	"context"

	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/orgadmins"
)

type OrgAdminsRepository interface {
	Create(ctx context.Context, input CreateOrgAdminInput) error
	GetOne(ctx context.Context, input GetOrgAdminInput) (*orgadmins.OrgAdmin, error)
	GetMany(ctx context.Context, input GetManyOrgAdminsInput) ([]*orgadmins.OrgAdmin, error)
	Delete(ctx context.Context, input DeleteOrgAdminInput) error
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
	ErrOrgAdminExists = herodot.ErrConflict.WithReason("DATABASE: OrgAdmin exists")
)
