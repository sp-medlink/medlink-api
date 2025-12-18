package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/orgmgmt/domain"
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

	orgId, err := pgxhelper.CreateReturning[string](ctx, trans, createOrganization(input))
	if err != nil {
		return "", err
	}

	return orgId, nil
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
		"oa.admin_id",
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
	).From("organizations o").Join("orgs_admins oa ON o.id = oa.org_id")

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
		"oa.admin_id",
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
