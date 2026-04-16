package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/apptmgmt/domain"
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
