package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/prescriptions/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type PrescriptionsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.PrescriptionsRepository = (*PrescriptionsRepositoryPg)(nil)

func NewPrescriptionsRepositoryPg(pg *pgxpool.Pool) *PrescriptionsRepositoryPg {
	return &PrescriptionsRepositoryPg{pg: pg}
}

func selectQuery() squirrel.SelectBuilder {
	return pgxhelper.Builder.Select(
		"p.id",
		"p.appointment_id",
		"p.doctor_id",
		"p.drug_name",
		"p.dose",
		"p.frequency",
		"p.duration_days",
		"p.notes",
		"p.created_at",
	).From("prescriptions p")
}

func (r *PrescriptionsRepositoryPg) Create(ctx context.Context, input domain.CreateInput) (string, error) {
	setMap := squirrel.Eq{
		"appointment_id": input.AppointmentID,
		"doctor_id":      input.DoctorID,
		"drug_name":      input.DrugName,
		"dose":           input.Dose,
		"frequency":      input.Frequency,
		"notes":          input.Notes,
	}
	if input.DurationDays != nil {
		setMap["duration_days"] = *input.DurationDays
	}

	stmt := pgxhelper.Builder.
		Insert("prescriptions").
		SetMap(setMap).
		Suffix("RETURNING id")
	return pgxhelper.CreateReturning[string](ctx, r.pg, stmt)
}

func (r *PrescriptionsRepositoryPg) GetManyByAppointment(ctx context.Context, apptID string) ([]*domain.Prescription, error) {
	stmt := selectQuery().
		Where(squirrel.Eq{"p.appointment_id": apptID}).
		OrderBy("p.created_at ASC")
	rows, err := pgxhelper.NewRL[domain.Prescription](domain.ErrPrescriptionNotFound).GetMany(ctx, r.pg, stmt)
	if err != nil {
		return nil, err
	}
	return rows, nil
}

func (r *PrescriptionsRepositoryPg) Delete(ctx context.Context, id string) error {
	stmt := pgxhelper.Builder.
		Delete("prescriptions").
		Where(squirrel.Eq{"id": id})
	return pgxhelper.Delete(ctx, r.pg, stmt)
}
