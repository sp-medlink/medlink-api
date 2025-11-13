package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/docdepmgmt/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type DoctorsDepartmentsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.DoctorsDepartmentsRepository = (*DoctorsDepartmentsRepositoryPg)(nil)

func NewDoctorsDepartmentsRepositoryPg(pg *pgxpool.Pool) *DoctorsDepartmentsRepositoryPg {
	return &DoctorsDepartmentsRepositoryPg{pg: pg}
}

func (r *DoctorsDepartmentsRepositoryPg) Create(ctx context.Context, tx pgx.Tx, input domain.CreateDoctorDepartmentInput) (string, error) {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	depId, err := pgxhelper.CreateReturning[string](ctx, trans, createDoctorDepartment(input))
	if err != nil {
		return "", err
	}

	return depId, nil
}

func createDoctorDepartment(input domain.CreateDoctorDepartmentInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("doctors_departments").
		SetMap(squirrel.Eq{
			"doctor_id":     input.DoctorID,
			"department_id": input.DepartmentID,
			"position":      input.Position,
			"description":   input.Description,
		}).Suffix("RETURNING id")
}

func (r *DoctorsDepartmentsRepositoryPg) GetOne(ctx context.Context, input domain.GetDoctorDepartmentInput) (*domain.DoctorDepartment, error) {
	dep, err := pgxhelper.NewRL[domain.DoctorDepartment](domain.ErrDocDepNotFound).GetOne(ctx, r.pg, selectDoctorDepartment(input))
	if err != nil {
		return nil, err
	}

	return &dep, nil
}

func selectDoctorDepartment(input domain.GetDoctorDepartmentInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"dd.id",
		"d.id",
		"d.name",
		"o.id",
		"o.name",
		"dd.position",
		"dd.description",
		"dd.rating",
		"dd.is_active",
		"dd.created_at",
		"dd.updated_at",
	).From("doctors_departments dd").
		Join("departments d ON d.id = dd.department_id").
		Join("organizations o ON o.id = d.org_id")

	stmt = stmt.Where(squirrel.Eq{"dd.id": input.DoctorDepartmentID})

	return stmt
}

func (r *DoctorsDepartmentsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyDoctorsDepartmentsInput) ([]*domain.DoctorDepartment, error) {
	deps, err := pgxhelper.NewRL[domain.DoctorDepartment](domain.ErrDocDepNotFound).GetMany(ctx, r.pg, selectManyDoctorsDepartments(input))
	if err != nil {
		return nil, err
	}

	return deps, nil
}

func selectManyDoctorsDepartments(input domain.GetManyDoctorsDepartmentsInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"dd.id",
		"dep.id",
		"dep.name",
		"o.id",
		"o.name",
		"dd.position",
		"dd.description",
		"dd.rating",
		"dd.is_active",
		"dd.created_at",
		"dd.updated_at",
	).From("doctors_departments dd").
		Join("departments dep ON dep.id = dd.department_id").
		Join("organizations o ON o.id = d.org_id").
		Join("doctors doc ON doc.id = dd.doctor_id")

	stmt = stmt.Where(squirrel.And{
		squirrel.Eq{"doc.id": input.DoctorID},
		squirrel.Eq{"dep.is_active": input.IsActive},
	})

	return stmt
}
