package domain

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/user/models"
)

type OrganizationsRepository interface {
	GetOne(ctx context.Context, input GetOrganizationInput) (*models.Organization, error)
	GetMany(ctx context.Context, input GetManyOrganizationsInput) ([]*models.Organization, error)
}

type GetOrganizationInput struct {
	OrganizationID string
}

type GetManyOrganizationsInput struct {
	IsActive bool
}
