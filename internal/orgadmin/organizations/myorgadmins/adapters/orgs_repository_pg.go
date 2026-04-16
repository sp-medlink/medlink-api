package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/models"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/organizations/myorgadmins/domain"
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
