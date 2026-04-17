package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/admin/doctors/orgdocs/domain"
	"github.com/sp-medlink/medlink-api/internal/admin/repository/docdepts"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type DoctorDepartmentsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.DoctorDepartmentsRepository = (*DoctorDepartmentsRepositoryPg)(nil)

func NewDoctorDepartmentsRepositoryPg(pg *pgxpool.Pool) *DoctorDepartmentsRepositoryPg {
	return &DoctorDepartmentsRepositoryPg{pg: pg}
}

func (r *DoctorDepartmentsRepositoryPg) GetOne(ctx context.Context, input domain.GetDoctorDepartmentInput) (*docdepts.DoctorDepartment, error) {
	doc, err := pgxhelper.NewRL[docdepts.DoctorDepartment](docdepts.ErrDocDepNotFound).GetOne(ctx, r.pg, selectDoctorDepartment(input))
	if err != nil {
		return nil, err
	}

	return &doc, nil
}

func selectDoctorDepartment(input domain.GetDoctorDepartmentInput) squirrel.SelectBuilder {
	stmt := docdepts.SelectDoctorDepartment()

	stmt = stmt.Where(squirrel.Eq{"dd.id": input.DoctorDepartmentID})

	return stmt
}

func (r *DoctorDepartmentsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyDoctorDepartmentsInput) ([]*docdepts.DoctorDepartment, error) {
	docs, err := pgxhelper.NewRL[docdepts.DoctorDepartment](docdepts.ErrDocDepNotFound).GetMany(ctx, r.pg, selectManyDoctorDepartments(input))
	if err != nil {
		return nil, err
	}

	return docs, nil
}

func selectManyDoctorDepartments(input domain.GetManyDoctorDepartmentsInput) squirrel.SelectBuilder {
	stmt := docdepts.SelectDoctorDepartment()

	stmt = stmt.Where(squirrel.Eq{"dep.id": input.DepartmentID})

	return stmt
}
