package domain

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/orgadmins"
)

type OrgsAdminsRepository interface {
	GetOne(ctx context.Context, input GetOrgAdminInput) (*orgadmins.OrgAdmin, error)
}

type GetOrgAdminInput struct {
	OrganizationID string
	AdminID        string
}
