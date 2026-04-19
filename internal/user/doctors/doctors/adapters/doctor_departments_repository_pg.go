package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/doctors/domain"
	"github.com/sp-medlink/medlink-api/internal/user/repository/docdepts"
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
	docs, err := pgxhelper.NewRL[docdepts.DoctorDepartment](docdepts.ErrDocDepNotFound).GetMany(ctx, r.pg, selectManyDoctors(input))
	if err != nil {
		return nil, err
	}

	return docs, nil
}

func selectManyDoctors(input domain.GetManyDoctorDepartmentsInput) squirrel.SelectBuilder {
	stmt := docdepts.SelectDoctorDepartment()

	// The "exclude self" filter only makes sense when the caller is
	// actually a doctor. Patients hit this endpoint too (via the
	// `allowRequest=true` variant of AuthDoctorMiddleware), in which
	// case no doctor id is set in context and DoctorID comes through
	// as "". Feeding "" into a uuid comparison errors out in Postgres.
	where := squirrel.And{
		squirrel.Eq{"dep.id": input.DepartmentID},
		squirrel.Eq{"dd.is_active": input.IsActive},
	}
	if input.DoctorID != "" {
		where = append(where, squirrel.NotEq{"doc.id": input.DoctorID})
	}
	stmt = stmt.Where(where)

	return stmt
}
