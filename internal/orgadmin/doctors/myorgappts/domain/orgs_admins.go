package domain

import (
	"context"

	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/orgadmins"
)

type OrgsAdminsRepository interface {
	GetOne(ctx context.Context, input GetOrgAdminInput) (*orgadmins.OrgAdmin, error)
}

type GetOrgAdminInput struct {
	OrganizationID string
	AdminID        string
}

var (
	ErrOrgAdminNotFound = herodot.ErrNotFound.WithReason("DATABASE: OrgAdmin not found")
)
