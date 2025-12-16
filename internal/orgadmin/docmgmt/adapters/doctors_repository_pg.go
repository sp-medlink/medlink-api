package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/docmgmt/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type DoctorsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.DoctorsRepository = (*DoctorsRepositoryPg)(nil)

func NewDoctorsRepositoryPg(pg *pgxpool.Pool) *DoctorsRepositoryPg {
	return &DoctorsRepositoryPg{pg: pg}
}

func (r *DoctorsRepositoryPg) GetOne(ctx context.Context, input domain.GetDoctorInput) (*domain.Doctor, error) {
	doc, err := pgxhelper.NewRL[domain.Doctor](domain.ErrDoctorNotFound).GetOne(ctx, r.pg, selectDoctor(input))
	if err != nil {
		return nil, err
	}

	return &doc, nil
}

func selectDoctor(input domain.GetDoctorInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"dd.id",
		"doc.id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"doc.experience",
		"dep.id",
		"dep.name",
		"org.id",
		"org.name",
		"dd.position",
		"dd.description",
		"dd.rating",
		"dd.is_active",
		"dd.created_at",
		"dd.updated_at",
	).From("doctors_departments dd").
		Join("doctors doc ON doc.id = dd.doctor_id").
		Join("users u ON u.id = doc.user_id").
		Join("departments dep ON dep.id = dd.department_id").
		Join("organizations org ON org.id = dep.org_id")

	stmt = stmt.Where(squirrel.Eq{"dd.id": input.DoctorDepartmentID})

	return stmt
}

func (r *DoctorsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyDoctorsInput) ([]*domain.Doctor, error) {
	docs, err := pgxhelper.NewRL[domain.Doctor](domain.ErrDoctorNotFound).GetMany(ctx, r.pg, selectManyDoctors(input))
	if err != nil {
		return nil, err
	}

	return docs, nil
}

func selectManyDoctors(input domain.GetManyDoctorsInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"dd.id",
		"doc.id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"doc.experience",
		"dep.id",
		"dep.name",
		"org.id",
		"org.name",
		"dd.position",
		"dd.description",
		"dd.rating",
		"dd.is_active",
		"dd.created_at",
		"dd.updated_at",
	).From("doctors_departments dd").
		Join("doctors doc ON doc.id = dd.doctor_id").
		Join("users u ON u.id = doc.user_id").
		Join("departments dep ON dep.id = dd.department_id").
		Join("organizations org ON org.id = dep.org_id")

	stmt = stmt.Where(squirrel.Eq{"dep.id": input.DepartmentID})

	return stmt
}

func (r *DoctorsRepositoryPg) Delete(ctx context.Context, input domain.DeleteDoctorInput) error {
	return pgxhelper.Delete(ctx, r.pg, deleteDoctor(input))
}

func deleteDoctor(input domain.DeleteDoctorInput) squirrel.DeleteBuilder {
	return pgxhelper.Builder.
		Delete("doctors_departments").
		Where(squirrel.Eq{"id": input.DoctorDepartmentID})
}
