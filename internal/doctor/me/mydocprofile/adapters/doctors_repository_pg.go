package adapters

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/mydocprofile/domain"
	"github.com/sp-medlink/medlink-api/internal/doctor/repository/doctors"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type DoctorsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.DoctorsRepository = (*DoctorsRepositoryPg)(nil)

func NewDoctorsRepositoryPg(pg *pgxpool.Pool) *DoctorsRepositoryPg {
	return &DoctorsRepositoryPg{pg: pg}
}

func (r *DoctorsRepositoryPg) Create(ctx context.Context, tx pgx.Tx, input domain.CreateDoctorInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	if err := pgxhelper.Create(ctx, trans, createDoctor(input)); err != nil {
		return err
	}

	return nil
}

func createDoctor(input domain.CreateDoctorInput) squirrel.InsertBuilder {
	setMap := squirrel.Eq{
		"user_id":             input.UserID,
		"education":           input.Education,
		"experience":          input.Experience,
		"license_number":      input.LicenseNumber,
		"license_country":     input.LicenseCountry,
		"verification_status": doctors.VerificationStatusPending,
	}
	if input.LicenseIssuedAt != "" {
		setMap["license_issued_at"] = input.LicenseIssuedAt
	}
	if input.LicenseExpiresAt != "" {
		setMap["license_expires_at"] = input.LicenseExpiresAt
	}

	return pgxhelper.Builder.
		Insert("doctors").
		SetMap(setMap)
}

func (r *DoctorsRepositoryPg) GetOne(ctx context.Context, input domain.GetDoctorInput) (*doctors.Doctor, error) {
	doc, err := pgxhelper.NewRL[doctors.Doctor](doctors.ErrDocNotFound).GetOne(ctx, r.pg, selectDoctor(input))
	if err != nil {
		return nil, err
	}

	return &doc, nil
}

func selectDoctor(input domain.GetDoctorInput) squirrel.SelectBuilder {
	stmt := doctors.SelectDoctor()

	stmt = stmt.Where(squirrel.Eq{"d.user_id": input.UserID})

	return stmt
}

func (r *DoctorsRepositoryPg) Update(ctx context.Context, input domain.UpdateDoctorInput) error {
	err := pgxhelper.Update(ctx, r.pg, updateDoctor(input))
	if err != nil {
		return err
	}

	return nil
}

func updateDoctor(input domain.UpdateDoctorInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("doctors").
		SetMap(squirrel.Eq{
			"education":  input.Education,
			"experience": input.Experience,
			"updated_at": time.Now(),
		}).
		Where(squirrel.Eq{"user_id": input.UserID})
}

func (r *DoctorsRepositoryPg) Resubmit(ctx context.Context, input domain.ResubmitDoctorInput) error {
	return pgxhelper.Update(ctx, r.pg, resubmitDoctor(input))
}

// resubmitDoctor wipes the prior review trail (`rejection_reason`,
// `verified_by`, `verified_at`) and drops the row back into `pending`
// with the new profile + license data. The admin queue will pick it
// up as a fresh submission.
func resubmitDoctor(input domain.ResubmitDoctorInput) squirrel.UpdateBuilder {
	setMap := squirrel.Eq{
		"education":           input.Education,
		"experience":          input.Experience,
		"license_number":      input.LicenseNumber,
		"license_country":     input.LicenseCountry,
		"license_issued_at":   nil,
		"license_expires_at":  nil,
		"verification_status": doctors.VerificationStatusPending,
		"rejection_reason":    "",
		"verified_by":         nil,
		"verified_at":         nil,
		"updated_at":          time.Now(),
	}
	if input.LicenseIssuedAt != "" {
		setMap["license_issued_at"] = input.LicenseIssuedAt
	}
	if input.LicenseExpiresAt != "" {
		setMap["license_expires_at"] = input.LicenseExpiresAt
	}

	return pgxhelper.Builder.
		Update("doctors").
		SetMap(setMap).
		Where(squirrel.Eq{"user_id": input.UserID})
}

func (r *DoctorsRepositoryPg) Delete(ctx context.Context, tx pgx.Tx, input domain.DeleteDoctorInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	return pgxhelper.Delete(ctx, trans, deleteDoctor(input))
}

func deleteDoctor(input domain.DeleteDoctorInput) squirrel.DeleteBuilder {
	return pgxhelper.Builder.
		Delete("doctors").
		Where(squirrel.Eq{"user_id": input.UserID})
}
