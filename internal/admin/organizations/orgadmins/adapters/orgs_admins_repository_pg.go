package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/admin/organizations/orgadmins/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type OrgAdminsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.OrgAdminsRepository = (*OrgAdminsRepositoryPg)(nil)

func NewOrgAdminsRepositoryPg(pg *pgxpool.Pool) *OrgAdminsRepositoryPg {
	return &OrgAdminsRepositoryPg{pg: pg}
}

func (r *OrgAdminsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyOrgAdminsInput) ([]*domain.OrgAdmin, error) {
	orgs, err := pgxhelper.NewRL[domain.OrgAdmin](domain.ErrOrgAdminNotFound).GetMany(ctx, r.pg, selectManyOrgAdmins(input))
	if err != nil {
		return nil, err
	}

	return orgs, nil
}

func selectManyOrgAdmins(input domain.GetManyOrgAdminsInput) squirrel.SelectBuilder {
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

	stmt = stmt.Where(squirrel.Eq{"oa.org_id": input.OrganizationID})

	return stmt
}
