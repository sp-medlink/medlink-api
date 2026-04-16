package adapters

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/departments/mydeptmgmt/domain"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/models"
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

	deptId, err := pgxhelper.CreateReturning[string](ctx, trans, createDepartment(input))
	if err != nil {
		return "", err
	}

	return deptId, nil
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

	stmt = stmt.Where(squirrel.Eq{"d.org_id": input.OrganizationID})

	return stmt
}

func (r *DepartmentsRepositoryPg) SetActiveStatus(ctx context.Context, tx pgx.Tx, input domain.SetDepartmentActiveStatusInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	return pgxhelper.Update(ctx, trans, setDepartmentStatus(input))
}

func setDepartmentStatus(input domain.SetDepartmentActiveStatusInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("departments").
		SetMap(squirrel.Eq{
			"is_active":  input.IsActive,
			"updated_at": time.Now(),
		}).
		Where(squirrel.Eq{"id": input.DepartmentID})
}

func (r *DepartmentsRepositoryPg) Update(ctx context.Context, input domain.UpdateDepartmentInput) error {
	return pgxhelper.Update(ctx, r.pg, updateDepartment(input))
}

func updateDepartment(input domain.UpdateDepartmentInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("departments").
		SetMap(squirrel.Eq{
			"name":       input.Name,
			"code":       input.Code,
			"updated_at": time.Now(),
		}).
		Where(squirrel.Eq{"id": input.DepartmentID})
}

func (r *DepartmentsRepositoryPg) Delete(ctx context.Context, input domain.DeleteDepartmentInput) error {
	return pgxhelper.Delete(ctx, r.pg, deleteDepartment(input))
}

func deleteDepartment(input domain.DeleteDepartmentInput) squirrel.DeleteBuilder {
	return pgxhelper.Builder.
		Delete("departments").
		Where(squirrel.Eq{"id": input.DepartmentID})
}
