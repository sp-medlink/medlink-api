package adapters

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/mydocprofile/domain"
	"github.com/sp-medlink/medlink-api/internal/doctor/models"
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
	return pgxhelper.Builder.
		Insert("doctors").
		SetMap(squirrel.Eq{
			"user_id":    input.UserID,
			"education":  input.Education,
			"experience": input.Experience,
		})
}

func (r *DoctorsRepositoryPg) GetOne(ctx context.Context, input domain.GetDoctorInput) (*models.Doctor, error) {
	doc, err := pgxhelper.NewRL[models.Doctor](models.ErrDocNotFound).GetOne(ctx, r.pg, selectDoctor(input))
	if err != nil {
		return nil, err
	}

	return &doc, nil
}

func selectDoctor(input domain.GetDoctorInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"d.id",
		"d.user_id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"d.education",
		"d.experience",
		"d.created_at",
		"d.updated_at",
	).From("doctors d").
		Join("users u ON d.user_id = u.id")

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
