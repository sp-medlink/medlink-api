package adapters

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/mydepts/domain"
	"github.com/sp-medlink/medlink-api/internal/doctor/models"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type DoctorDepartmentsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.DoctorDepartmentsRepository = (*DoctorDepartmentsRepositoryPg)(nil)

func NewDoctorDepartmentsRepositoryPg(pg *pgxpool.Pool) *DoctorDepartmentsRepositoryPg {
	return &DoctorDepartmentsRepositoryPg{pg: pg}
}

func (r *DoctorDepartmentsRepositoryPg) Create(ctx context.Context, tx pgx.Tx, input domain.CreateDoctorDepartmentInput) (string, error) {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	docDeptId, err := pgxhelper.CreateReturning[string](ctx, trans, createDoctorDepartment(input))
	if err != nil {
		return "", err
	}

	return docDeptId, nil
}

func createDoctorDepartment(input domain.CreateDoctorDepartmentInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("doctors_departments").
		SetMap(squirrel.Eq{
			"doctor_id":                input.DoctorID,
			"department_id":            input.DepartmentID,
			"position":                 input.Position,
			"description":              input.Description,
			"appt_duration_in_minutes": input.ApptDurationInMinutes,
		}).Suffix("RETURNING id")
}

func (r *DoctorDepartmentsRepositoryPg) GetOne(ctx context.Context, input domain.GetDoctorDepartmentInput) (*models.DoctorDepartment, error) {
	dep, err := pgxhelper.NewRL[models.DoctorDepartment](models.ErrDocDepNotFound).GetOne(ctx, r.pg, selectDoctorDepartment(input))
	if err != nil {
		return nil, err
	}

	return &dep, nil
}

func selectDoctorDepartment(input domain.GetDoctorDepartmentInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"dd.id",
		"dd.doctor_id",
		"dep.id",
		"dep.name",
		"o.id",
		"o.name",
		"dd.position",
		"dd.description",
		"dd.appt_duration_in_minutes",
		"dd.is_dept_admin",
		"dd.rating",
		"dd.is_enabled",
		"dd.is_active",
		"dd.created_at",
		"dd.updated_at",
	).From("doctors_departments dd").
		Join("departments dep ON dep.id = dd.department_id").
		Join("organizations o ON o.id = d.org_id")

	stmt = stmt.Where(squirrel.Eq{"dd.id": input.DoctorDepartmentID})

	return stmt
}

func (r *DoctorDepartmentsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyDoctorsDepartmentsInput) ([]*models.DoctorDepartment, error) {
	deps, err := pgxhelper.NewRL[models.DoctorDepartment](models.ErrDocDepNotFound).GetMany(ctx, r.pg, selectManyDoctorsDepartments(input))
	if err != nil {
		return nil, err
	}

	return deps, nil
}

func selectManyDoctorsDepartments(input domain.GetManyDoctorsDepartmentsInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"dd.id",
		"dd.doctor_id",
		"dep.id",
		"dep.name",
		"o.id",
		"o.name",
		"dd.position",
		"dd.description",
		"dd.appt_duration_in_minutes",
		"dd.is_dept_admin",
		"dd.rating",
		"dd.is_enabled",
		"dd.is_active",
		"dd.created_at",
		"dd.updated_at",
	).From("doctors_departments dd").
		Join("departments dep ON dep.id = dd.department_id").
		Join("organizations o ON o.id = d.org_id")

	stmt = stmt.Where(squirrel.Eq{"dd.doctor_id": input.DoctorID})

	return stmt
}

func (r *DoctorDepartmentsRepositoryPg) Update(ctx context.Context, input domain.UpdateDoctorDepartmentInput) error {
	return pgxhelper.Update(ctx, r.pg, updateDoctorDepartment(input))
}

func updateDoctorDepartment(input domain.UpdateDoctorDepartmentInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("doctors_departments").
		SetMap(squirrel.Eq{
			"position":                 input.Position,
			"description":              input.Description,
			"appt_duration_in_minutes": input.ApptDurationInMinutes,
			"updated_at":               time.Now(),
		}).
		Where(squirrel.Eq{"id": input.DoctorDepartmentID})
}

func (r *DoctorDepartmentsRepositoryPg) Delete(ctx context.Context, input domain.DeleteDoctorDepartmentInput) error {
	return pgxhelper.Delete(ctx, r.pg, deleteDoctorDepartment(input))
}

func deleteDoctorDepartment(input domain.DeleteDoctorDepartmentInput) squirrel.DeleteBuilder {
	return pgxhelper.Builder.
		Delete("doctors_departments").
		Where(squirrel.Eq{"id": input.DoctorDepartmentID})
}

func (r *DoctorDepartmentsRepositoryPg) SetActiveStatus(ctx context.Context, tx pgx.Tx, input domain.SetDoctorDepartmentActiveStatusInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	return pgxhelper.Update(ctx, trans, setDoctorDepartmentActiveStatus(input))
}

func setDoctorDepartmentActiveStatus(input domain.SetDoctorDepartmentActiveStatusInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("doctors_departments").
		SetMap(squirrel.Eq{
			"is_active":  input.IsActive,
			"updated_at": time.Now(),
		}).
		Where(squirrel.Eq{"id": input.DoctorDepartmentID})
}
