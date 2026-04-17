package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/doctors/domain"
	"github.com/sp-medlink/medlink-api/internal/user/models"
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

	stmt = stmt.Where(squirrel.Eq{"dd.id": input.DoctorDepartmentID})

	return stmt
}

func (r *DoctorDepartmentsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyDoctorDepartmentsInput) ([]*models.DoctorDepartment, error) {
	docs, err := pgxhelper.NewRL[models.DoctorDepartment](models.ErrDocDepNotFound).GetMany(ctx, r.pg, selectManyDoctors(input))
	if err != nil {
		return nil, err
	}

	return docs, nil
}

func selectManyDoctors(input domain.GetManyDoctorDepartmentsInput) squirrel.SelectBuilder {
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

	stmt = stmt.Where(squirrel.And{
		squirrel.Eq{"dep.id": input.DepartmentID},
		squirrel.Eq{"dd.is_active": input.IsActive},
		squirrel.NotEq{"doc.id": input.DoctorID},
	})

	return stmt
}
