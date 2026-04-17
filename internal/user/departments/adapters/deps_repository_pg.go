package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/departments/domain"
	"github.com/sp-medlink/medlink-api/internal/user/models"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type DepartmentsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.DepartmentsRepository = (*DepartmentsRepositoryPg)(nil)

func NewDepartmentsRepositoryPg(pg *pgxpool.Pool) *DepartmentsRepositoryPg {
	return &DepartmentsRepositoryPg{pg: pg}
}

func (r *DepartmentsRepositoryPg) GetOne(ctx context.Context, input domain.GetDepartmentInput) (*models.Department, error) {
	dep, err := pgxhelper.NewRL[models.Department](models.ErrDepNotFound).GetOne(ctx, r.pg, selectDepartment(input))
	if err != nil {
		return nil, err
	}

	return &dep, nil
}

func selectDepartment(input domain.GetDepartmentInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"d.id",
		"o.id",
		"o.name",
		"d.name",
		"d.code",
		"d.is_enabled",
		"d.is_active",
		"d.created_at",
		"d.updated_at",
	).From("departments d").
		Join("organizations o ON o.id = d.org_id")

	stmt = stmt.Where(squirrel.Eq{"d.id": input.DepartmentID})

	return stmt
}

func (r *DepartmentsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyDepartmentsInput) ([]*models.Department, error) {
	deps, err := pgxhelper.NewRL[models.Department](models.ErrDepNotFound).GetMany(ctx, r.pg, selectManyDepartments(input))
	if err != nil {
		return nil, err
	}

	return deps, nil
}

func selectManyDepartments(input domain.GetManyDepartmentsInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"d.id",
		"o.id",
		"o.name",
		"d.name",
		"d.code",
		"d.is_enabled",
		"d.is_active",
		"d.created_at",
		"d.updated_at",
	).From("departments d").
		Join("organizations o ON o.id = d.org_id")

	stmt = stmt.Where(squirrel.And{
		squirrel.Eq{"d.org_id": input.OrganizationID},
		squirrel.Eq{"d.is_active": input.IsActive},
	})

	return stmt
}
