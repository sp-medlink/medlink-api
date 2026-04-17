package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/models"
	"github.com/sp-medlink/medlink-api/internal/user/organizations/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type OrganizationsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.OrganizationsRepository = (*OrganizationsRepositoryPg)(nil)

func NewOrganizationsRepositoryPg(pg *pgxpool.Pool) *OrganizationsRepositoryPg {
	return &OrganizationsRepositoryPg{pg: pg}
}

func (r *OrganizationsRepositoryPg) GetOne(ctx context.Context, input domain.GetOrganizationInput) (*models.Organization, error) {
	org, err := pgxhelper.NewRL[models.Organization](models.ErrOrgNotFound).GetOne(ctx, r.pg, selectOrganization(input))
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
		"o.address",
		"o.phone_number",
		"o.working_hours",
		"o.rating",
		"o.is_active",
		"o.created_at",
		"o.updated_at",
	).From("organizations o")

	stmt = stmt.Where(squirrel.Eq{"o.id": input.OrganizationID})

	return stmt
}

func (r *OrganizationsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyOrganizationsInput) ([]*models.Organization, error) {
	orgs, err := pgxhelper.NewRL[models.Organization](models.ErrOrgNotFound).GetMany(ctx, r.pg, selectManyOrganizations(input))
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
		"o.address",
		"o.phone_number",
		"o.working_hours",
		"o.rating",
		"o.is_active",
		"o.created_at",
		"o.updated_at",
	).From("organizations o")

	stmt = stmt.Where(squirrel.Eq{"o.is_active": input.IsActive})

	return stmt
}
