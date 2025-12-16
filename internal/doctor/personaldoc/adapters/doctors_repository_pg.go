package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/personaldoc/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type DoctorsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.DoctorsRepository = (*DoctorsRepositoryPg)(nil)

func NewDoctorsRepositoryPg(pg *pgxpool.Pool) *DoctorsRepositoryPg {
	return &DoctorsRepositoryPg{pg: pg}
}

func (r *DoctorsRepositoryPg) Create(ctx context.Context, tx pgx.Tx, input domain.CreateDoctorInput) (string, error) {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	docId, err := pgxhelper.CreateReturning[string](ctx, trans, createDoctor(input))
	if err != nil {
		return "", err
	}

	return docId, nil
}

func createDoctor(input domain.CreateDoctorInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("doctors").
		SetMap(squirrel.Eq{
			"user_id":    input.UserID,
			"experience": input.Experience,
		}).Suffix("RETURNING id")
}

func (r *DoctorsRepositoryPg) GetOne(ctx context.Context, input domain.GetDoctorInput) (*domain.Doctor, error) {
	doc, err := pgxhelper.NewRL[domain.Doctor](domain.ErrDocNotFound).GetOne(ctx, r.pg, selectDoctor(input))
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
		"d.experience",
		"d.created_at",
		"d.updated_at",
	).From("doctors d").
		Join("users u ON d.user_id = u.id")

	stmt = stmt.Where(squirrel.Eq{"d.user_id": input.UserID})

	return stmt
}
