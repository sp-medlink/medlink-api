package adapters

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/doctors/mydeptdocs/domain"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/models"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type DoctorDepartmentsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.DoctorDepartmentsRepository = (*DoctorDepartmentsRepositoryPg)(nil)

func NewDoctorDepartmentsRepositoryPg(pg *pgxpool.Pool) *DoctorDepartmentsRepositoryPg {
	return &DoctorDepartmentsRepositoryPg{pg: pg}
}

func (r *DoctorDepartmentsRepositoryPg) GetOne(ctx context.Context, input domain.GetDoctorDepartmentInput) (*models.DoctorDepartment, error) {
	doc, err := pgxhelper.NewRL[models.DoctorDepartment](models.ErrDocDepNotFound).GetOne(ctx, r.pg, selectDoctorDepartment(input))
	if err != nil {
		return nil, err
	}

	return &doc, nil
}

func selectDoctorDepartment(input domain.GetDoctorDepartmentInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"dd.id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"doc.education",
		"doc.experience",
		"dep.id",
		"dep.name",
		"org.id",
		"org.name",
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
		Join("doctors doc ON doc.id = dd.doctor_id").
		Join("users u ON u.id = doc.user_id").
		Join("departments dep ON dep.id = dd.department_id").
		Join("organizations org ON org.id = dep.org_id")

	if input.DoctorDepartmentID != "" {
		stmt = stmt.Where(squirrel.Eq{"dd.id": input.DoctorDepartmentID})
	} else {
		stmt = stmt.Where(squirrel.And{
			squirrel.Eq{"doc.id": input.DoctorID},
			squirrel.Eq{"dep.id": input.DepartmentID},
		})
	}

	return stmt
}

func (r *DoctorDepartmentsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyDoctorDepartmentsInput) ([]*models.DoctorDepartment, error) {
	docs, err := pgxhelper.NewRL[models.DoctorDepartment](models.ErrDocDepNotFound).GetMany(ctx, r.pg, selectManyDoctorDepartments(input))
	if err != nil {
		return nil, err
	}

	return docs, nil
}

func selectManyDoctorDepartments(input domain.GetManyDoctorDepartmentsInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"dd.id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"doc.education",
		"doc.experience",
		"dep.id",
		"dep.name",
		"org.id",
		"org.name",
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
		Join("doctors doc ON doc.id = dd.doctor_id").
		Join("users u ON u.id = doc.user_id").
		Join("departments dep ON dep.id = dd.department_id").
		Join("organizations org ON org.id = dep.org_id")

	stmt = stmt.Where(squirrel.Eq{"dep.id": input.DepartmentID})

	return stmt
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

	return pgxhelper.Update(ctx, trans, setDoctorDepartmentAdminStatus(input))
}

func setDoctorDepartmentAdminStatus(input domain.SetDoctorDepartmentActiveStatusInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("doctors_departments").
		SetMap(squirrel.Eq{
			"is_active":  input.IsActive,
			"updated_at": time.Now(),
		}).
		Where(squirrel.Eq{"id": input.DoctorDepartmentID})
}
