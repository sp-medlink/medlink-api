package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

/*
!!!
!!! TODO: DODELAT' PG QUERIES !!!
!!!
*/

type DoctorsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.DoctorsRepository = (*DoctorsRepositoryPg)(nil)

func NewDoctorsRepositoryPg(pg *pgxpool.Pool) *DoctorsRepositoryPg {
	return &DoctorsRepositoryPg{pg: pg}
}

func (r *DoctorsRepositoryPg) GetOne(ctx context.Context, input domain.GetDoctorInput) (*domain.Doctor, error) {
	dep, err := pgxhelper.NewRL[domain.Doctor](domain.ErrDoctorNotFound).GetOne(ctx, r.pg, selectDoctor(input))
	if err != nil {
		return nil, err
	}

	return &dep, nil
}

func selectDoctor(input domain.GetDoctorInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"d.id",
		"o.id",
		"o.name",
		"d.name",
		"d.code",
		"d.created_at",
		"d.updated_at",
	).From("departments d").
		Join("organizations o ON o.id = d.org_id")

	stmt = stmt.Where(squirrel.Eq{"d.id": input.DoctorDepartmentID})

	return stmt
}

func (r *DoctorsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyDoctorsInput) ([]*domain.Doctor, error) {
	deps, err := pgxhelper.NewRL[domain.Doctor](domain.ErrDoctorNotFound).GetMany(ctx, r.pg, selectManyDoctors(input))
	if err != nil {
		return nil, err
	}

	return deps, nil
}

func selectManyDoctors(input domain.GetManyDoctorsInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"d.id",
		"o.id",
		"o.name",
		"d.name",
		"d.code",
		"d.created_at",
		"d.updated_at",
	).From("departments d").
		Join("organizations o ON o.id = d.org_id")

	stmt = stmt.Where(squirrel.Eq{"d.org_id": input.DepartmentID})

	return stmt
}
