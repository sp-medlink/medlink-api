package adapters

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/me/myappts/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type AppointmentsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.AppointmentsRepository = (*AppointmentsRepositoryPg)(nil)

func NewAppointmentsRepositoryPg(pg *pgxpool.Pool) *AppointmentsRepositoryPg {
	return &AppointmentsRepositoryPg{pg: pg}
}

func (r *AppointmentsRepositoryPg) Create(ctx context.Context, input domain.CreateAppointmentInput) (string, error) {
	apptId, err := pgxhelper.CreateReturning[string](ctx, r.pg, createAppointment(input))
	if err != nil {
		return "", err
	}

	return apptId, nil
}

func createAppointment(input domain.CreateAppointmentInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("appointments").
		SetMap(squirrel.Eq{
			"user_id":        input.UserID,
			"doctor_dept_id": input.DoctorDepartmentID,
			"date":           input.Date,
			"time":           input.Time,
			"is_online":      input.IsOnline,
		}).Suffix("RETURNING id")
}

func (r *AppointmentsRepositoryPg) GetOne(ctx context.Context, input domain.GetAppointmentInput) (*domain.Appointment, error) {
	org, err := pgxhelper.NewRL[domain.Appointment](domain.ErrApptNotFound).GetOne(ctx, r.pg, selectAppointment(input))
	if err != nil {
		return nil, err
	}

	return &org, nil
}

func selectAppointment(input domain.GetAppointmentInput) squirrel.SelectBuilder {
	stmt := selectAppointmentQuery()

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
	stmt := selectAppointmentQuery()

	stmt = stmt.Where(squirrel.Eq{"a.user_id": input.UserID})

	if input.OrderBy != "" {
		stmt = stmt.OrderBy(input.OrderBy)
	}

	return stmt
}

func (r *AppointmentsRepositoryPg) Update(ctx context.Context, input domain.UpdateAppointmentInput) error {
	err := pgxhelper.Update(ctx, r.pg, updateAppointment(input))
	if err != nil {
		return err
	}

	return nil
}

func updateAppointment(input domain.UpdateAppointmentInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("appointments").
		SetMap(squirrel.Eq{
			"date":       input.Date,
			"time":       input.Time,
			"is_online":  input.IsOnline,
			"updated_at": time.Now(),
		}).
		Where(squirrel.Eq{"id": input.AppointmentID})
}

// Cancel flips an appointment into the `cancelled` terminal state and
// records who did it and why. Split from Update because cancellation
// is a state transition, not a data edit — keeps the "valid status
// preconditions" check contained to one place in the service.
func (r *AppointmentsRepositoryPg) Cancel(ctx context.Context, input domain.CancelAppointmentInput) error {
	return pgxhelper.Update(ctx, r.pg, cancelAppointment(input))
}

func cancelAppointment(input domain.CancelAppointmentInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("appointments").
		SetMap(squirrel.Eq{
			"status":              domain.StatusCancelled,
			"cancellation_reason": input.Reason,
			"cancelled_by":        input.CancelledBy,
			"updated_at":          time.Now(),
		}).
		Where(squirrel.Eq{"id": input.AppointmentID})
}

func (r *AppointmentsRepositoryPg) Delete(ctx context.Context, input domain.DeleteAppointmentInput) error {
	err := pgxhelper.Delete(ctx, r.pg, deleteAppointment(input))
	if err != nil {
		return err
	}

	return nil
}

func deleteAppointment(input domain.DeleteAppointmentInput) squirrel.DeleteBuilder {
	return pgxhelper.Builder.
		Delete("appointments").
		Where(squirrel.Eq{"id": input.AppointmentID})
}

func selectAppointmentQuery() squirrel.SelectBuilder {
	return pgxhelper.Builder.Select(
		"a.id",
		"a.user_id",
		"a.doctor_dept_id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"dep.id",
		"dep.name",
		"org.id",
		"org.name",
		"a.date",
		"a.time",
		"a.is_online",
		"a.is_enabled",
		"a.is_on_schedule",
		"a.status",
		"a.cancellation_reason",
		"a.cancelled_by",
		"a.created_at",
		"a.updated_at",
		"dd.appt_duration_in_minutes",
	).From("appointments a").
		Join("doctors_departments dd ON dd.id = a.doctor_dept_id").
		Join("doctors doc ON doc.id = dd.doctor_id").
		Join("users u ON u.id = doc.user_id").
		Join("departments dep ON dep.id = dd.department_id").
		Join("organizations org ON org.id = dep.org_id")
}
