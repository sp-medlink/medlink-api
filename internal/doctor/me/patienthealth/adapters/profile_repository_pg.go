package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/patienthealth/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type ProfilesRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.ProfilesRepository = (*ProfilesRepositoryPg)(nil)

func NewProfilesRepositoryPg(pg *pgxpool.Pool) *ProfilesRepositoryPg {
	return &ProfilesRepositoryPg{pg: pg}
}

// Read-only view of `patient_health_profiles`. The table + write path
// live in the patient-facing `myhealth` module; this adapter simply
// re-reads whatever the patient last saved so the doctor can see
// allergies / chronic conditions during a visit.
func (r *ProfilesRepositoryPg) GetByUserID(ctx context.Context, userID string) (*domain.Profile, error) {
	stmt := pgxhelper.Builder.Select(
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
	).From("patient_health_profiles phps").
		Where(squirrel.Eq{"phps.user_id": userID})

	row, err := pgxhelper.NewRL[domain.Profile](domain.ErrProfileNotFound).GetOne(ctx, r.pg, stmt)
	if err != nil {
		return nil, err
	}
	return &row, nil
}
