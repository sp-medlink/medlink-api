package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/doctors/mydeptsched/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type ScheduleRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.ScheduleRepository = (*ScheduleRepositoryPg)(nil)

func NewScheduleRepositoryPg(pg *pgxpool.Pool) *ScheduleRepositoryPg {
	return &ScheduleRepositoryPg{pg: pg}
}

func (r *ScheduleRepositoryPg) GetMany(ctx context.Context, input domain.GetManyScheduleInput) ([]*domain.Schedule, error) {
	schedules, err := pgxhelper.NewRL[domain.Schedule](domain.ErrScheduleNotFound).GetMany(ctx, r.pg, selectManyDoctorsSchedule(input))
	if err != nil {
		return nil, err
	}

	return schedules, nil
}

func selectManyDoctorsSchedule(input domain.GetManyScheduleInput) squirrel.SelectBuilder {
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

	stmt = stmt.Where(squirrel.Eq{"ds.doctor_dept_id": input.DoctorDepartmentID})

	if input.OrderBy != "" {
		stmt = stmt.OrderBy(input.OrderBy)
	}

	return stmt
}
