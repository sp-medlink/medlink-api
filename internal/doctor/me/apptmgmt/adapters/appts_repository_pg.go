package adapters

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/apptmgmt/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type AppointmentsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.AppointmentsRepository = (*AppointmentsRepositoryPg)(nil)

func NewAppointmentsRepositoryPg(pg *pgxpool.Pool) *AppointmentsRepositoryPg {
	return &AppointmentsRepositoryPg{pg: pg}
}

func (r *AppointmentsRepositoryPg) GetOne(ctx context.Context, input domain.GetAppointmentInput) (*domain.Appointment, error) {
	org, err := pgxhelper.NewRL[domain.Appointment](domain.ErrApptNotFound).GetOne(ctx, r.pg, selectAppointment(input))
	if err != nil {
		return nil, err
	}

	return &org, nil
}

func selectAppointment(input domain.GetAppointmentInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"a.id",
		"a.user_id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"a.doctor_dept_id",
		"a.date",
		"a.time",
		"a.is_online",
		"a.is_enabled",
		"a.is_on_schedule",
		"a.created_at",
		"a.updated_at",
	).From("appointments a").
		Join("users u ON u.id = a.user_id")

	stmt = stmt.Where(squirrel.Eq{"a.id": input.AppointmentID})

	return stmt
}

func (r *AppointmentsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyAppointmentsInput) ([]*domain.Appointment, error) {
	orgs, err := pgxhelper.NewRL[domain.Appointment](domain.ErrApptNotFound).GetMany(ctx, r.pg, selectManyAppointments(input))
	if err != nil {
		return nil, err
	}

	return orgs, nil
}

func selectManyAppointments(input domain.GetManyAppointmentsInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"a.id",
		"a.user_id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"a.doctor_dept_id",
		"a.date",
		"a.time",
		"a.is_online",
		"a.is_enabled",
		"a.is_on_schedule",
		"a.created_at",
		"a.updated_at",
	).From("appointments a").
		Join("users u ON u.id = a.user_id")

	stmt = stmt.Where(squirrel.Eq{"a.doctor_dept_id": input.DoctorDepartmentID})

	if input.DateFrom != "" {
		stmt = stmt.Where(squirrel.GtOrEq{"a.date": input.DateFrom})
	}
	if input.DateTo != "" {
		stmt = stmt.Where(squirrel.LtOrEq{"a.date": input.DateTo})
	}

	if input.OrderBy != "" {
		stmt = stmt.OrderBy(input.OrderBy)
	}

	return stmt
}

func (r *AppointmentsRepositoryPg) SetOnScheduleStatus(ctx context.Context, input domain.SetAppointmentStatusInput) error {
	err := pgxhelper.Update(ctx, r.pg, setAppointmentStatus(input))
	if err != nil {
		return err
	}

	return nil
}

func setAppointmentStatus(input domain.SetAppointmentStatusInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("appointments").
		SetMap(squirrel.Eq{
			"is_on_schedule": input.IsOnSchedule,
			"updated_at":     time.Now(),
		}).
		Where(squirrel.Eq{"id": input.AppointmentID})
}
