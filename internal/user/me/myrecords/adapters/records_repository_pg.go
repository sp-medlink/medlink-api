package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/me/myrecords/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type EncountersPg struct {
	pg *pgxpool.Pool
}

var _ domain.EncountersRepository = (*EncountersPg)(nil)

func NewEncountersPg(pg *pgxpool.Pool) *EncountersPg {
	return &EncountersPg{pg: pg}
}

func (r *EncountersPg) GetByAppointment(ctx context.Context, apptID string) (*domain.Encounter, error) {
	stmt := pgxhelper.Builder.Select(
		"e.id",
		"e.appointment_id",
		"e.doctor_id",
		"e.note",
		"e.diagnosis",
		"e.follow_up",
		"e.created_at",
		"e.updated_at",
	).From("encounters e").
		Where(squirrel.Eq{"e.appointment_id": apptID})

	row, err := pgxhelper.NewRL[domain.Encounter](domain.ErrEncounterNotFound).GetOne(ctx, r.pg, stmt)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// --- Prescriptions -----------------------------------------------

type PrescriptionsPg struct {
	pg *pgxpool.Pool
}

var _ domain.PrescriptionsRepository = (*PrescriptionsPg)(nil)

func NewPrescriptionsPg(pg *pgxpool.Pool) *PrescriptionsPg {
	return &PrescriptionsPg{pg: pg}
}

func selectPrescriptionQuery() squirrel.SelectBuilder {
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

func (r *PrescriptionsPg) GetManyByAppointment(ctx context.Context, apptID string) ([]*domain.Prescription, error) {
	stmt := selectPrescriptionQuery().
		Where(squirrel.Eq{"p.appointment_id": apptID}).
		OrderBy("p.created_at ASC")
	return pgxhelper.NewRL[domain.Prescription](domain.ErrPrescriptionNotFound).GetMany(ctx, r.pg, stmt)
}

func (r *PrescriptionsPg) GetManyByUser(ctx context.Context, input domain.GetManyByUserInput) ([]*domain.Prescription, error) {
	stmt := selectPrescriptionQuery().
		Join("appointments a ON a.id = p.appointment_id").
		Where(squirrel.Eq{"a.user_id": input.UserID}).
		OrderBy("p.created_at DESC")

	limit := input.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	stmt = stmt.Limit(uint64(limit))

	return pgxhelper.NewRL[domain.Prescription](domain.ErrPrescriptionNotFound).GetMany(ctx, r.pg, stmt)
}

// --- Appt ownership probe ---------------------------------------

type ApptsPg struct {
	pg *pgxpool.Pool
}

var _ domain.AppointmentsRepository = (*ApptsPg)(nil)

func NewApptsPg(pg *pgxpool.Pool) *ApptsPg {
	return &ApptsPg{pg: pg}
}

func (r *ApptsPg) OwnedByUser(ctx context.Context, userID, apptID string) (bool, error) {
	// Lean SELECT — we only need to know if the row exists for this
	// (user, appt) pair. No need to hydrate the full appointment.
	type row struct {
		ID string
	}
	stmt := pgxhelper.Builder.Select("a.id").
		From("appointments a").
		Where(squirrel.Eq{"a.id": apptID, "a.user_id": userID})

	rows, err := pgxhelper.NewRL[row](domain.ErrApptNotOwned).GetMany(ctx, r.pg, stmt)
	if err != nil {
		return false, err
	}
	return len(rows) > 0, nil
}
