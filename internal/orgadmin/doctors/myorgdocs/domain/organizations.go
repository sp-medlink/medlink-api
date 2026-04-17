package domain

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/organizations"
)

type OrganizationsRepository interface {
	GetOne(ctx context.Context, input GetOrganizationInput) (*organizations.Organization, error)
}

type GetOrganizationInput struct {
	OrganizationID string
}
