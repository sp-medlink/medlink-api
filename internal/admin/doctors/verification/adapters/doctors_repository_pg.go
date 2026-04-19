package adapters

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/admin/doctors/verification/domain"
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

func (r *DoctorsRepositoryPg) GetOne(ctx context.Context, input domain.GetDoctorInput) (*doctors.Doctor, error) {
	doc, err := pgxhelper.NewRL[doctors.Doctor](doctors.ErrDocNotFound).GetOne(ctx, r.pg, selectDoctor(input))
	if err != nil {
		return nil, err
	}

	return &doc, nil
}

func selectDoctor(input domain.GetDoctorInput) squirrel.SelectBuilder {
	stmt := doctors.SelectDoctor()

	stmt = stmt.Where(squirrel.Eq{"d.id": input.DoctorID})

	return stmt
}

func (r *DoctorsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyDoctorsInput) ([]*doctors.Doctor, error) {
	docs, err := pgxhelper.NewRL[doctors.Doctor](doctors.ErrDocNotFound).GetMany(ctx, r.pg, selectManyDoctors(input))
	if err != nil {
		return nil, err
	}

	return docs, nil
}

func selectManyDoctors(input domain.GetManyDoctorsInput) squirrel.SelectBuilder {
	stmt := doctors.SelectDoctor()

	if input.VerificationStatus != "" {
		stmt = stmt.Where(squirrel.Eq{"d.verification_status": input.VerificationStatus})
	}

	orderBy := "d.created_at ASC"
	if input.OrderBy != "" {
		orderBy = input.OrderBy
	}
	stmt = stmt.OrderBy(orderBy)

	return stmt
}

func (r *DoctorsRepositoryPg) UpdateStatus(ctx context.Context, input domain.UpdateStatusInput) error {
	return pgxhelper.Update(ctx, r.pg, updateStatus(input))
}

func updateStatus(input domain.UpdateStatusInput) squirrel.UpdateBuilder {
	setMap := squirrel.Eq{
		"verification_status": input.VerificationStatus,
		"rejection_reason":    input.RejectionReason,
		"updated_at":          time.Now(),
	}

	switch input.VerificationStatus {
	case doctors.VerificationStatusApproved:
		setMap["verified_by"] = input.VerifiedBy
		setMap["verified_at"] = time.Now()
	case doctors.VerificationStatusRejected, doctors.VerificationStatusRevoked:
		setMap["verified_by"] = input.VerifiedBy
		setMap["verified_at"] = time.Now()
	}

	return pgxhelper.Builder.
		Update("doctors").
		SetMap(setMap).
		Where(squirrel.Eq{"id": input.DoctorID})
}
