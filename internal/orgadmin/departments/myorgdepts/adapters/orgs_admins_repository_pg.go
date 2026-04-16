package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/departments/myorgdepts/domain"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/models"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type OrgsAdminsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.OrgsAdminsRepository = (*OrgsAdminsRepositoryPg)(nil)

func NewOrgsAdminsRepositoryPg(pg *pgxpool.Pool) *OrgsAdminsRepositoryPg {
	return &OrgsAdminsRepositoryPg{pg: pg}
}

func (r *OrgsAdminsRepositoryPg) GetOne(ctx context.Context, input domain.GetOrgAdminInput) (*models.OrgAdmin, error) {
	org, err := pgxhelper.NewRL[models.OrgAdmin](models.ErrOrgAdminNotFound).GetOne(ctx, r.pg, selectOrgAdmin(input))
	if err != nil {
		return nil, err
	}

	return &org, nil
}

func selectOrgAdmin(input domain.GetOrgAdminInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"oa.org_id",
		"u.id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"oa.created_at",
		"oa.updated_at",
	).From("orgs_admins oa").
		Join("users u ON u.id = oa.admin_id")

	stmt = stmt.Where(squirrel.And{
		squirrel.Eq{"oa.org_id": input.OrganizationID},
		squirrel.Eq{"oa.admin_id": input.AdminID},
	})

	return stmt
}
