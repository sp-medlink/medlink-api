package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type OrgsAdminsRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateOrgAdminInput) error
}

type CreateOrgAdminInput struct {
	OrganizationID string
	AdminID        string
}

type GetOrgAdminInput struct {
	OrganizationID string
	AdminID        string
}
