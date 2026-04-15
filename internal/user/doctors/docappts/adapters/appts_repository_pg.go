package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/docappts/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type AppointmentsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.AppointmentsRepository = (*AppointmentsRepositoryPg)(nil)

func NewAppointmentsRepositoryPg(pg *pgxpool.Pool) *AppointmentsRepositoryPg {
	return &AppointmentsRepositoryPg{pg: pg}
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
		"a.doctor_dept_id",
		"a.date",
		"a.time",
		"a.created_at",
		"a.updated_at",
	).From("appointments a")

	stmt = stmt.Where(squirrel.And{
		squirrel.Eq{"a.doctor_dept_id": input.DoctorDepartmentID},
		squirrel.GtOrEq{"a.date": input.DateFrom},
	})

	if input.DateTo != "" {
		stmt = stmt.Where(squirrel.LtOrEq{"a.date": input.DateTo})
	}

	if input.OrderBy != "" {
		stmt = stmt.OrderBy(input.OrderBy)
	}

	return stmt
}
