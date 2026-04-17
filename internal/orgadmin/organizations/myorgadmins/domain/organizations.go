package domain

import (
	"context"

	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/organizations"
)

type OrganizationsRepository interface {
	GetOne(ctx context.Context, input GetOrganizationInput) (*organizations.Organization, error)
}

type GetOrganizationInput struct {
	OrganizationID string
}

var (
	ErrOrgInactive = herodot.ErrConflict.WithReason("ORG-ADMIN: Organization status is inactive")
)
