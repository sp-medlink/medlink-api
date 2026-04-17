package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/departments/domain"
	"github.com/sp-medlink/medlink-api/internal/user/repository/departments"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type DepartmentsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.DepartmentsRepository = (*DepartmentsRepositoryPg)(nil)

func NewDepartmentsRepositoryPg(pg *pgxpool.Pool) *DepartmentsRepositoryPg {
	return &DepartmentsRepositoryPg{pg: pg}
}

func (r *DepartmentsRepositoryPg) GetOne(ctx context.Context, input domain.GetDepartmentInput) (*departments.Department, error) {
	dep, err := pgxhelper.NewRL[departments.Department](departments.ErrDepNotFound).GetOne(ctx, r.pg, selectDepartment(input))
	if err != nil {
		return nil, err
	}

	return &dep, nil
}

func selectDepartment(input domain.GetDepartmentInput) squirrel.SelectBuilder {
	stmt := departments.SelectDepartment()

	stmt = stmt.Where(squirrel.Eq{"d.id": input.DepartmentID})

	return stmt
}

func (r *DepartmentsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyDepartmentsInput) ([]*departments.Department, error) {
	deps, err := pgxhelper.NewRL[departments.Department](departments.ErrDepNotFound).GetMany(ctx, r.pg, selectManyDepartments(input))
	if err != nil {
		return nil, err
	}

	return deps, nil
}

func selectManyDepartments(input domain.GetManyDepartmentsInput) squirrel.SelectBuilder {
	stmt := departments.SelectDepartment()

	stmt = stmt.Where(squirrel.And{
		squirrel.Eq{"d.org_id": input.OrganizationID},
		squirrel.Eq{"d.is_active": input.IsActive},
	})

	return stmt
}
