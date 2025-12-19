package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/departments/myorgdepts/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type DepartmentsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.DepartmentsRepository = (*DepartmentsRepositoryPg)(nil)

func NewDepartmentsRepositoryPg(pg *pgxpool.Pool) *DepartmentsRepositoryPg {
	return &DepartmentsRepositoryPg{pg: pg}
}

func (r *DepartmentsRepositoryPg) Create(ctx context.Context, tx pgx.Tx, input domain.CreateDepartmentInput) (string, error) {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	depId, err := pgxhelper.CreateReturning[string](ctx, trans, createDepartment(input))
	if err != nil {
		return "", err
	}

	return depId, nil
}

func createDepartment(input domain.CreateDepartmentInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("departments").
		SetMap(squirrel.Eq{
			"org_id": input.OrganizationID,
			"name":   input.Name,
			"code":   input.Code,
		}).Suffix("RETURNING id")
}

func (r *DepartmentsRepositoryPg) GetOne(ctx context.Context, input domain.GetDepartmentInput) (*domain.Department, error) {
	dep, err := pgxhelper.NewRL[domain.Department](domain.ErrDepNotFound).GetOne(ctx, r.pg, selectDepartment(input))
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
		"d.is_active",
		"d.created_at",
		"d.updated_at",
	).From("departments d").
		Join("organizations o ON o.id = d.org_id")

	stmt = stmt.Where(squirrel.Eq{"d.id": input.DepartmentID})

	return stmt
}

func (r *DepartmentsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyDepartmentsInput) ([]*domain.Department, error) {
	deps, err := pgxhelper.NewRL[domain.Department](domain.ErrDepNotFound).GetMany(ctx, r.pg, selectManyDepartments(input))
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
		"d.is_active",
		"d.created_at",
		"d.updated_at",
	).From("departments d").
		Join("organizations o ON o.id = d.org_id")

	stmt = stmt.Where(squirrel.Eq{"d.org_id": input.OrganizationID})

	return stmt
}
