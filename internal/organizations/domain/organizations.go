package domain

import (
	"context"

	"github.com/ory/herodot"
)

type OrganizationsRepository interface {
	GetMany(ctx context.Context, input GetManyOrganizationsInput) ([]*Organization, error)
	GetOne(ctx context.Context, input GetOrganizationInput) (*Organization, error)
}

type Organization struct{}

type GetManyOrganizationsInput struct{}

type GetOrganizationInput struct {
	ID string
}

var (
	ErrOrganizationNotFound = herodot.ErrNotFound.WithReason("DATABASE: Organization not found")
)
