package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/schedule/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type ScheduleRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.ScheduleRepository = (*ScheduleRepositoryPg)(nil)

func NewScheduleRepositoryPg(pg *pgxpool.Pool) *ScheduleRepositoryPg {
	return &ScheduleRepositoryPg{pg: pg}
}

func (r *ScheduleRepositoryPg) Create(ctx context.Context, tx pgx.Tx, input domain.CreateScheduleInput) (string, error) {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	depId, err := pgxhelper.CreateReturning[string](ctx, trans, createDoctorSchedule(input))
	if err != nil {
		return "", err
	}

	return depId, nil
}

func createDoctorSchedule(input domain.CreateScheduleInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("doctors_schedule").
		SetMap(squirrel.Eq{
			"doctor_dep_id": input.DoctorDepartmentID,
			"weekday":       input.Weekday,
			"start_time":    input.StartTime,
			"end_time":      input.EndTime,
		}).Suffix("RETURNING id")
}

func (r *ScheduleRepositoryPg) GetMany(ctx context.Context, input domain.GetManyScheduleInput) ([]*domain.Schedule, error) {
	deps, err := pgxhelper.NewRL[domain.Schedule](domain.ErrScheduleNotFound).GetMany(ctx, r.pg, selectManyDoctorsSchedule(input))
	if err != nil {
		return nil, err
	}

	return deps, nil
}

func selectManyDoctorsSchedule(input domain.GetManyScheduleInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"ds.id",
		"ds.doctor_dep_id",
		"ds.weekday",
		"ds.start_time",
		"ds.end_time",
		"ds.is_active",
		"ds.created_at",
		"ds.updated_at",
	).From("doctors_schedule ds")

	stmt = stmt.Where(squirrel.Eq{"ds.doctor_dep_id": input.DoctorDepartmentID})

	return stmt
}
