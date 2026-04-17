package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/admin/organizations/orgmgmt/domain"
	"github.com/sp-medlink/medlink-api/internal/admin/repository/organizations"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type OrganizationsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.OrganizationsRepository = (*OrganizationsRepositoryPg)(nil)

func NewOrganizationsRepositoryPg(pg *pgxpool.Pool) *OrganizationsRepositoryPg {
	return &OrganizationsRepositoryPg{pg: pg}
}

func (r *OrganizationsRepositoryPg) GetOne(ctx context.Context, input domain.GetOrganizationInput) (*organizations.Organization, error) {
	org, err := pgxhelper.NewRL[organizations.Organization](organizations.ErrOrgNotFound).GetOne(ctx, r.pg, selectOrganization(input))
	if err != nil {
		return nil, err
	}

	return &org, nil
}

func selectOrganization(input domain.GetOrganizationInput) squirrel.SelectBuilder {
	stmt := organizations.SelectOrganization()

	stmt = stmt.Where(squirrel.Eq{"o.id": input.OrganizationID})

	return stmt
}

func (r *OrganizationsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyOrganizationsInput) ([]*organizations.Organization, error) {
	orgs, err := pgxhelper.NewRL[organizations.Organization](organizations.ErrOrgNotFound).GetMany(ctx, r.pg, selectManyOrganizations(input))
	if err != nil {
		return nil, err
	}

	return orgs, nil
}

func selectManyOrganizations(input domain.GetManyOrganizationsInput) squirrel.SelectBuilder {
	stmt := organizations.SelectOrganization().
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
