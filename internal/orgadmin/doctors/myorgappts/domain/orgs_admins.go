package domain

import (
	"context"

	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/models"
)

type OrgsAdminsRepository interface {
	GetOne(ctx context.Context, input GetOrgAdminInput) (*models.OrgAdmin, error)
}

type GetOrgAdminInput struct {
	OrganizationID string
	AdminID        string
}

var (
	ErrOrgAdminNotFound = herodot.ErrNotFound.WithReason("DATABASE: OrgAdmin not found")
)
