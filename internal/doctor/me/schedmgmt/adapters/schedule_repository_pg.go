package adapters

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/schedmgmt/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type ScheduleRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.ScheduleRepository = (*ScheduleRepositoryPg)(nil)

func NewScheduleRepositoryPg(pg *pgxpool.Pool) *ScheduleRepositoryPg {
	return &ScheduleRepositoryPg{pg: pg}
}

func (r *ScheduleRepositoryPg) Create(ctx context.Context, tx pgx.Tx, input domain.CreateScheduleInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	if err := pgxhelper.Create(ctx, trans, createDoctorSchedule(input)); err != nil {
		return err
	}

	return nil
}

func createDoctorSchedule(input domain.CreateScheduleInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("doctors_schedule").
		SetMap(squirrel.Eq{
			"doctor_dept_id": input.DoctorDepartmentID,
			"weekday":        input.Weekday,
			"start_time":     input.StartTime,
			"end_time":       input.EndTime,
		})
}

func (r *ScheduleRepositoryPg) GetOne(ctx context.Context, input domain.GetScheduleInput) (*domain.Schedule, error) {
	schedule, err := pgxhelper.NewRL[domain.Schedule](domain.ErrScheduleNotFound).GetOne(ctx, r.pg, selectDoctorSchedule(input))
	if err != nil {
		return nil, err
	}

	return &schedule, nil
}

func selectDoctorSchedule(input domain.GetScheduleInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"ds.id",
		"ds.doctor_dept_id",
		"ds.weekday",
		"ds.start_time",
		"ds.end_time",
		"ds.is_active",
		"dd.is_active",
		"dep.is_active",
		"o.is_active",
		"ds.created_at",
		"ds.updated_at",
	).From("doctors_schedule ds").
		Join("doctors_departments dd ON dd.id = ds.doctor_dept_id").
		Join("departments dep ON dep.id = dd.department_id").
		Join("organizations o ON o.id = dep.org_id")

	stmt = stmt.Where(squirrel.Eq{"ds.id": input.ScheduleID})

	return stmt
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
		"ds.is_active",
		"dd.is_active",
		"dep.is_active",
		"o.is_active",
		"ds.created_at",
		"ds.updated_at",
	).From("doctors_schedule ds").
		Join("doctors_departments dd ON dd.id = ds.doctor_dept_id").
		Join("departments dep ON dep.id = dd.department_id").
		Join("organizations o ON o.id = dep.org_id")

	stmt = stmt.Where(squirrel.Eq{"ds.doctor_dept_id": input.DoctorDepartmentID})

	if input.OrderBy != "" {
		stmt = stmt.OrderBy(input.OrderBy)
	}

	return stmt
}

func (r *ScheduleRepositoryPg) Update(ctx context.Context, input domain.UpdateScheduleInput) error {
	return pgxhelper.Update(ctx, r.pg, updateSchedule(input))
}

func updateSchedule(input domain.UpdateScheduleInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("doctors_schedule").
		SetMap(squirrel.Eq{
			"weekday":    input.Weekday,
			"start_time": input.StartTime,
			"end_time":   input.EndTime,
			"updated_at": time.Now(),
		}).
		Where(squirrel.Eq{"id": input.ScheduleID})
}

func (r *ScheduleRepositoryPg) Delete(ctx context.Context, input domain.DeleteScheduleInput) error {
	return pgxhelper.Delete(ctx, r.pg, deleteSchedule(input))
}

func deleteSchedule(input domain.DeleteScheduleInput) squirrel.DeleteBuilder {
	return pgxhelper.Builder.
		Delete("doctors_schedule").
		Where(squirrel.Eq{"id": input.ScheduleID})
}

func (r *ScheduleRepositoryPg) UpdateStatus(ctx context.Context, tx pgx.Tx, input domain.SetScheduleStatusInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	return pgxhelper.Update(ctx, trans, setScheduleStatus(input))
}

func setScheduleStatus(input domain.SetScheduleStatusInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("doctors_schedule").
		SetMap(squirrel.Eq{
			"is_active":  input.IsActive,
			"updated_at": time.Now(),
		}).
		Where(squirrel.Eq{"id": input.ScheduleID})
}
