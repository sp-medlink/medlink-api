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

func (r *OrganizationsRepositoryPg) GetOne(ctx context.Context, input domain.GetOrganizationInput) (*domain.Organization, error) {
	org, err := pgxhelper.NewRL[domain.Organization](domain.ErrOrgNotFound).GetOne(ctx, r.pg, selectOrganization(input))
	if err != nil {
		return nil, err
	}

	return &org, nil
}

func selectOrganization(input domain.GetOrganizationInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"o.id",
		"o.avatar_path",
		"o.name",
		"o.uin",
		"o.address",
		"o.phone_number",
		"o.launch_date",
		"o.working_hours",
		"o.rating",
		"o.is_active",
		"o.created_at",
		"o.updated_at",
	).From("organizations o")

	stmt = stmt.Where(squirrel.Eq{"o.id": input.OrganizationID})

	return stmt
}

func (r *OrganizationsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyOrganizationsInput) ([]*domain.Organization, error) {
	orgs, err := pgxhelper.NewRL[domain.Organization](domain.ErrOrgNotFound).GetMany(ctx, r.pg, selectManyOrganizations(input))
	if err != nil {
		return nil, err
	}

	return orgs, nil
}

func selectManyOrganizations(input domain.GetManyOrganizationsInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"o.id",
		"o.avatar_path",
		"o.name",
		"o.uin",
		"o.address",
		"o.phone_number",
		"o.launch_date",
		"o.working_hours",
		"o.rating",
		"o.is_active",
		"o.created_at",
		"o.updated_at",
	).From("organizations o").
		Join("orgs_admins oa ON o.id = oa.org_id")

	stmt = stmt.Where(squirrel.Eq{"oa.admin_id": input.AdminID})

	return stmt
}

func (r *OrganizationsRepositoryPg) Delete(ctx context.Context, input domain.DeleteOrganizationInput) error {
	return pgxhelper.Delete(ctx, r.pg, deleteOrganization(input))
}

func deleteOrganization(input domain.DeleteOrganizationInput) squirrel.DeleteBuilder {
	return pgxhelper.Builder.
		Delete("organizations").
		Where(squirrel.Eq{"id": input.OrganizationID})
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
