package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/admin/organizations/orgmgmt/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

// OrgsAdminsRepositoryPg implements the tiny slice of orgs_admins writes
// the platform-admin needs when bootstrapping a new organization. It
// deliberately does not expose Get/Delete: ongoing admin curation lives
// in the org-admin namespace.
type OrgsAdminsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.OrgsAdminsRepository = (*OrgsAdminsRepositoryPg)(nil)

func NewOrgsAdminsRepositoryPg(pg *pgxpool.Pool) *OrgsAdminsRepositoryPg {
	return &OrgsAdminsRepositoryPg{pg: pg}
}

func (r *OrgsAdminsRepositoryPg) Create(ctx context.Context, tx pgx.Tx, input domain.CreateOrgAdminInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	return pgxhelper.Create(ctx, trans, createOrgAdmin(input))
}

func createOrgAdmin(input domain.CreateOrgAdminInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("orgs_admins").
		SetMap(squirrel.Eq{
			"org_id":   input.OrganizationID,
			"admin_id": input.AdminID,
		})
}
