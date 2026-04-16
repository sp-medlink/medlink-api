package domain

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/orgadmin/models"
)

type OrganizationsRepository interface {
	GetOne(ctx context.Context, input GetOrganizationInput) (*models.Organization, error)
}

type GetOrganizationInput struct {
	OrganizationID string
}
