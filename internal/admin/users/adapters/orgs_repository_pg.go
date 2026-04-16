package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/admin/users/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type OrganizationsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.OrganizationsRepository = (*OrganizationsRepositoryPg)(nil)

func NewOrganizationsRepositoryPg(pg *pgxpool.Pool) *OrganizationsRepositoryPg {
	return &OrganizationsRepositoryPg{pg: pg}
}

func (r *OrganizationsRepositoryPg) DeleteMany(ctx context.Context, tx pgx.Tx, input domain.DeleteManyOrganizationsInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	return pgxhelper.Delete(ctx, trans, deleteManyOrganizations(input))
}

func deleteManyOrganizations(input domain.DeleteManyOrganizationsInput) squirrel.DeleteBuilder {
	/*
		subquery := pgxhelper.Builder.
			Select("oa.org_id").
			From("orgs_admins oa").
			Where(squirrel.Eq{"oa.admin_id": input.UserID}).
			GroupBy("oa.org_id").
			Having("COUNT(*) = 1")

		return pgxhelper.Builder.
			Delete("organizations").
			Where(squirrel.Expr("id IN (?)", subquery))
	*/

	return pgxhelper.Builder.
		Delete("organizations").
		Where(squirrel.Expr("id IN (?)", input.Subquery))
}
