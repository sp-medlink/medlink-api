package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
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

func (r *OrganizationsRepositoryPg) Create(ctx context.Context, tx pgx.Tx, input domain.CreateOrganizationInput) (string, error) {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	orgID, err := pgxhelper.CreateReturning[string](ctx, trans, createOrganization(input))
	if err != nil {
		return "", err
	}

	return orgID, nil
}

func createOrganization(input domain.CreateOrganizationInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("organizations").
		SetMap(squirrel.Eq{
			"avatar_path":   input.AvatarPath,
			"name":          input.Name,
			"uin":           input.UIN,
			"address":       input.Address,
			"phone_number":  input.PhoneNumber,
			"launch_date":   input.LaunchDate,
			"working_hours": input.WorkingHours,
		}).Suffix("RETURNING id")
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

func (r *OrganizationsRepositoryPg) GetMany(ctx context.Context, _ domain.GetManyOrganizationsInput) ([]*organizations.Organization, error) {
	orgs, err := pgxhelper.NewRL[organizations.Organization](organizations.ErrOrgNotFound).GetMany(ctx, r.pg, selectManyOrganizations())
	if err != nil {
		return nil, err
	}

	return orgs, nil
}

// selectManyOrganizations returns every organization on the platform
// (both active and inactive). This endpoint lives under the platform-admin
// namespace (`/user/admin/organizations`, gated by the `admin` base role)
// and is the oversight list for Medlink operators. Filtering by
// `orgs_admins` membership here is a category error — that's the job of
// the org-admin namespace (`/user/org-admin/organizations`).
func selectManyOrganizations() squirrel.SelectBuilder {
	return organizations.SelectOrganization()
}

func (r *OrganizationsRepositoryPg) Delete(ctx context.Context, input domain.DeleteOrganizationInput) error {
	return pgxhelper.Delete(ctx, r.pg, deleteOrganization(input))
}

func deleteOrganization(input domain.DeleteOrganizationInput) squirrel.DeleteBuilder {
	return pgxhelper.Builder.
		Delete("organizations").
		Where(squirrel.Eq{"id": input.OrganizationID})
}
