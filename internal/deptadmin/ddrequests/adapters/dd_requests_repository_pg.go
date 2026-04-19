package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/ddrequests/domain"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/repository/ddrequests"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type DDRequestsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.DDRequestsRepository = (*DDRequestsRepositoryPg)(nil)

func NewDDRequestsRepositoryPg(pg *pgxpool.Pool) *DDRequestsRepositoryPg {
	return &DDRequestsRepositoryPg{pg: pg}
}

func (r *DDRequestsRepositoryPg) Create(ctx context.Context, tx pgx.Tx, input domain.CreateDDRequestInput) (string, error) {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	docDeptId, err := pgxhelper.CreateReturning[string](ctx, trans, createDDRequest(input))
	if err != nil {
		return "", err
	}

	return docDeptId, nil
}

func createDDRequest(input domain.CreateDDRequestInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("dd_requests").
		SetMap(squirrel.Eq{
			"doctor_id":                input.DoctorID,
			"department_id":            input.DepartmentID,
			"position":                 input.Position,
			"description":              input.Description,
			"appt_duration_in_minutes": input.ApptDurationInMinutes,
		}).Suffix("RETURNING id")
}

func (r *DDRequestsRepositoryPg) GetOne(ctx context.Context, tx pgx.Tx, input domain.GetDDRequestInput) (*ddrequests.DDRequest, error) {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	dep, err := pgxhelper.NewRL[ddrequests.DDRequest](ddrequests.ErrDDRequestNotFound).GetOne(ctx, trans, selectDDRequest(input))
	if err != nil {
		return nil, err
	}

	return &dep, nil
}

func selectDDRequest(input domain.GetDDRequestInput) squirrel.SelectBuilder {
	stmt := ddrequests.SelectDDRequest()

	stmt = stmt.Where(squirrel.Eq{"ddr.id": input.RequestID})

	return stmt
}

func (r *DDRequestsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyDDRequestsInput) ([]*ddrequests.DDRequest, error) {
	deps, err := pgxhelper.NewRL[ddrequests.DDRequest](ddrequests.ErrDDRequestNotFound).GetMany(ctx, r.pg, selectManyDDRequests(input))
	if err != nil {
		return nil, err
	}

	return deps, nil
}

func selectManyDDRequests(input domain.GetManyDDRequestsInput) squirrel.SelectBuilder {
	stmt := ddrequests.SelectDDRequest()

	stmt = stmt.Where(squirrel.Eq{"dep.id": input.DepartmentID})

	return stmt
}

func (r *DDRequestsRepositoryPg) Delete(ctx context.Context, input domain.DeleteDDRequestInput) error {
	return pgxhelper.Delete(ctx, r.pg, deleteDDRequest(input))
}

func deleteDDRequest(input domain.DeleteDDRequestInput) squirrel.DeleteBuilder {
	return pgxhelper.Builder.
		Delete("dd_requests").
		Where(squirrel.Eq{"id": input.RequestID})
}
