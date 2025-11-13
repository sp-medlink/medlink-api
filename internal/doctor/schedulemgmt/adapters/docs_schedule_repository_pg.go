package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/schedulemgmt/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type DoctorsScheduleRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.DoctorsScheduleRepository = (*DoctorsScheduleRepositoryPg)(nil)

func NewDoctorsScheduleRepositoryPg(pg *pgxpool.Pool) *DoctorsScheduleRepositoryPg {
	return &DoctorsScheduleRepositoryPg{pg: pg}
}

func (r *DoctorsScheduleRepositoryPg) Create(ctx context.Context, tx pgx.Tx, input domain.CreateDoctorScheduleInput) (string, error) {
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

func createDoctorSchedule(input domain.CreateDoctorScheduleInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("doctors_schedule").
		SetMap(squirrel.Eq{
			"doctor_dep_id": input.DoctorDepartmentID,
			"weekday":       input.Weekday,
			"start_time":    input.StartTime,
			"end_time":      input.EndTime,
		}).Suffix("RETURNING id")
}

func (r *DoctorsScheduleRepositoryPg) GetMany(ctx context.Context, input domain.GetManyDoctorsScheduleInput) ([]*domain.DoctorSchedule, error) {
	deps, err := pgxhelper.NewRL[domain.DoctorSchedule](domain.ErrScheduleNotFound).GetMany(ctx, r.pg, selectManyDoctorsSchedule(input))
	if err != nil {
		return nil, err
	}

	return deps, nil
}

func selectManyDoctorsSchedule(input domain.GetManyDoctorsScheduleInput) squirrel.SelectBuilder {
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
