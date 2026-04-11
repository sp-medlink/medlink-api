package adapters

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/organizations/myorgmgmt/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type AppointmentsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.AppointmentsRepository = (*AppointmentsRepositoryPg)(nil)

func NewAppointmentsRepositoryPg(pg *pgxpool.Pool) *AppointmentsRepositoryPg {
	return &AppointmentsRepositoryPg{pg: pg}
}

func (r *AppointmentsRepositoryPg) SetEnabledStatus(ctx context.Context, tx pgx.Tx, input domain.SetAppointmentEnabledStatusInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	return pgxhelper.Update(ctx, r.pg, setAppointmentEnabledStatus(input))
}

func setAppointmentEnabledStatus(input domain.SetAppointmentEnabledStatusInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("appointments app").
		SetMap(squirrel.Eq{
			"is_enabled": input.IsEnabled,
			"updated_at": time.Now(),
		}).
		Suffix("FROM doctors_departments dd JOIN departments d ON d.id = dd.department_id WHERE dd.id = app.doctor_dept_id AND d.org_id = ? AND (app.date + app.time) >= ?",
			input.OrganizationID,
			input.FromDateAndTime,
		)
}
