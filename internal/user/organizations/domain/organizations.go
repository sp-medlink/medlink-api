package domain

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/user/repository/organizations"
)

type OrganizationsRepository interface {
	GetOne(ctx context.Context, input GetOrganizationInput) (*organizations.Organization, error)
	GetMany(ctx context.Context, input GetManyOrganizationsInput) ([]*organizations.Organization, error)
}

type GetOrganizationInput struct {
	OrganizationID string
}

type GetManyOrganizationsInput struct {
	IsActive bool
}
