package adapters

import (
	"context"
	"errors"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/encounters/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type EncountersRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.EncountersRepository = (*EncountersRepositoryPg)(nil)

func NewEncountersRepositoryPg(pg *pgxpool.Pool) *EncountersRepositoryPg {
	return &EncountersRepositoryPg{pg: pg}
}

func selectEncounterQuery() squirrel.SelectBuilder {
	return pgxhelper.Builder.Select(
		"e.id",
		"e.appointment_id",
		"e.doctor_id",
		"e.note",
		"e.diagnosis",
		"e.follow_up",
		"e.created_at",
		"e.updated_at",
	).From("encounters e")
}

func (r *EncountersRepositoryPg) GetByAppointment(ctx context.Context, apptID string) (*domain.Encounter, error) {
	stmt := selectEncounterQuery().Where(squirrel.Eq{"e.appointment_id": apptID})
	row, err := pgxhelper.NewRL[domain.Encounter](domain.ErrEncounterNotFound).GetOne(ctx, r.pg, stmt)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *EncountersRepositoryPg) Upsert(ctx context.Context, input domain.UpsertInput) error {
	stmt := pgxhelper.Builder.
		Insert("encounters").
		SetMap(squirrel.Eq{
			"appointment_id": input.AppointmentID,
			"doctor_id":      input.DoctorID,
			"note":           input.Note,
			"diagnosis":      input.Diagnosis,
			"follow_up":      input.FollowUp,
			"updated_at":     time.Now(),
		}).
		Suffix(`ON CONFLICT (appointment_id) DO UPDATE SET
			note = EXCLUDED.note,
			diagnosis = EXCLUDED.diagnosis,
			follow_up = EXCLUDED.follow_up,
			updated_at = EXCLUDED.updated_at`)

	if err := pgxhelper.Create(ctx, r.pg, stmt); err != nil {
		var pgErr interface{ SQLState() string }
		if errors.As(err, &pgErr) && pgErr.SQLState() == "23505" {
			// Re-run the upsert branch hit; safe to succeed.
			return nil
		}
		return err
	}
	return nil
}
