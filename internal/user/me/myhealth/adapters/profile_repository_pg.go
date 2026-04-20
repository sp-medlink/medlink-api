package adapters

import (
	"context"
	"errors"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/me/myhealth/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type ProfilesRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.ProfilesRepository = (*ProfilesRepositoryPg)(nil)

func NewProfilesRepositoryPg(pg *pgxpool.Pool) *ProfilesRepositoryPg {
	return &ProfilesRepositoryPg{pg: pg}
}

func selectQuery() squirrel.SelectBuilder {
	return pgxhelper.Builder.Select(
		"phps.user_id",
		"phps.blood_type",
		"phps.height_cm",
		"phps.weight_kg",
		"phps.allergies",
		"phps.chronic_conditions",
		"phps.current_medications",
		"phps.emergency_contact_name",
		"phps.emergency_contact_phone",
		"phps.notes",
		"phps.created_at",
		"phps.updated_at",
	).From("patient_health_profiles phps")
}

func (r *ProfilesRepositoryPg) GetByUserID(ctx context.Context, userID string) (*domain.Profile, error) {
	stmt := selectQuery().Where(squirrel.Eq{"phps.user_id": userID})
	row, err := pgxhelper.NewRL[domain.Profile](domain.ErrProfileNotFound).GetOne(ctx, r.pg, stmt)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// Upsert uses ON CONFLICT to keep the endpoint idempotent. GET and
// PUT on the patient side both go through this — PUT supplies the
// fields, GET skips the SET and just reads back whatever's there
// (after inserting an empty row the first time).
func (r *ProfilesRepositoryPg) Upsert(ctx context.Context, input domain.UpsertInput) (*domain.Profile, error) {
	setMap := squirrel.Eq{
		"user_id":                 input.UserID,
		"blood_type":              input.BloodType,
		"allergies":               input.Allergies,
		"chronic_conditions":      input.ChronicConditions,
		"current_medications":     input.CurrentMedications,
		"emergency_contact_name":  input.EmergencyContactName,
		"emergency_contact_phone": input.EmergencyContactPhone,
		"notes":                   input.Notes,
		"updated_at":              time.Now(),
	}
	if input.HeightCm != nil {
		setMap["height_cm"] = *input.HeightCm
	}
	if input.WeightKg != nil {
		setMap["weight_kg"] = *input.WeightKg
	}

	stmt := pgxhelper.Builder.
		Insert("patient_health_profiles").
		SetMap(setMap).
		Suffix(`ON CONFLICT (user_id) DO UPDATE SET
			blood_type = EXCLUDED.blood_type,
			height_cm = EXCLUDED.height_cm,
			weight_kg = EXCLUDED.weight_kg,
			allergies = EXCLUDED.allergies,
			chronic_conditions = EXCLUDED.chronic_conditions,
			current_medications = EXCLUDED.current_medications,
			emergency_contact_name = EXCLUDED.emergency_contact_name,
			emergency_contact_phone = EXCLUDED.emergency_contact_phone,
			notes = EXCLUDED.notes,
			updated_at = EXCLUDED.updated_at`)

	if err := pgxhelper.Create(ctx, r.pg, stmt); err != nil {
		// Unique-violation on user_id means the ON CONFLICT path ran
		// — treat as success and just read back the row.
		var pgErr errCarrier
		if errors.As(err, &pgErr) && pgErr.SQLState() == "23505" {
			return r.GetByUserID(ctx, input.UserID)
		}
		return nil, err
	}
	return r.GetByUserID(ctx, input.UserID)
}

// errCarrier is a minimal interface implemented by *pgconn.PgError.
// Declared locally so we don't have to import pgconn for one spot.
type errCarrier interface {
	SQLState() string
}
