package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/orgadmins"
)

type OrgsAdminsRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateOrgAdminInput) error
	GetOne(ctx context.Context, input GetOrgAdminInput) (*orgadmins.OrgAdmin, error)
}

type CreateOrgAdminInput struct {
	OrganizationID string
	AdminID        string
}

type GetOrgAdminInput struct {
	OrganizationID string
	AdminID        string
}
