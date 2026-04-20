package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/prescriptions/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type ApptsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.AppointmentsRepository = (*ApptsRepositoryPg)(nil)

func NewApptsRepositoryPg(pg *pgxpool.Pool) *ApptsRepositoryPg {
	return &ApptsRepositoryPg{pg: pg}
}

func (r *ApptsRepositoryPg) GetBrief(ctx context.Context, apptID string) (*domain.ApptBrief, error) {
	stmt := pgxhelper.Builder.Select(
		"a.id",
		"a.user_id",
		"a.doctor_dept_id",
		"dd.doctor_id",
		"a.status",
	).From("appointments a").
		Join("doctors_departments dd ON dd.id = a.doctor_dept_id").
		Where(squirrel.Eq{"a.id": apptID})

	row, err := pgxhelper.NewRL[domain.ApptBrief](domain.ErrApptNotFound).GetOne(ctx, r.pg, stmt)
	if err != nil {
		return nil, err
	}
	return &row, nil
}
