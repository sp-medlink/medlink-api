package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/organizations/myorgmgmt/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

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

	if err := pgxhelper.Create(ctx, trans, createOrgAdmin(input)); err != nil {
		return err
	}

	return nil
}

func createOrgAdmin(input domain.CreateOrgAdminInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("orgs_admins").
		SetMap(squirrel.Eq{
			"org_id":   input.OrganizationID,
			"admin_id": input.AdminID,
		})
}
