package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/docschedule/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type DoctorsScheduleRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.DoctorsScheduleRepository = (*DoctorsScheduleRepositoryPg)(nil)

func NewDoctorsScheduleRepositoryPg(pg *pgxpool.Pool) *DoctorsScheduleRepositoryPg {
	return &DoctorsScheduleRepositoryPg{pg: pg}
}

func (r *DoctorsScheduleRepositoryPg) GetMany(ctx context.Context, input domain.GetManyDoctorsScheduleInput) ([]*domain.DoctorSchedule, error) {
	deps, err := pgxhelper.NewRL[domain.DoctorSchedule](domain.ErrDocScheduleNotFound).GetMany(ctx, r.pg, selectManyDoctorsSchedule(input))
	if err != nil {
		return nil, err
	}

	return deps, nil
}

func selectManyDoctorsSchedule(input domain.GetManyDoctorsScheduleInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"ds.id",
		"ds.doctor_dept_id",
		"ds.weekday",
		"ds.start_time",
		"ds.end_time",
		"ds.is_enabled",
		"ds.is_active",
		"ds.created_at",
		"ds.updated_at",
	).From("doctors_schedule ds")

	stmt = stmt.Where(squirrel.And{
		squirrel.Eq{"ds.doctor_dept_id": input.DoctorDepartmentID},
		squirrel.Eq{"ds.is_active": input.IsActive},
	})

	if input.OrderBy != "" {
		stmt = stmt.OrderBy(input.OrderBy)
	}

	return stmt
}
