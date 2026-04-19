package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/ddrequests/domain"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/repository/ddrstatuses"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type DDRStatusesRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.DDRStatusesRepository = (*DDRStatusesRepositoryPg)(nil)

func NewDDRStatusesRepositoryPg(pg *pgxpool.Pool) *DDRStatusesRepositoryPg {
	return &DDRStatusesRepositoryPg{pg: pg}
}

func (r *DDRStatusesRepositoryPg) Create(ctx context.Context, tx pgx.Tx, input domain.CreateDDRStatusInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	err := pgxhelper.Create(ctx, trans, createDDRStatus(input))
	if err != nil {
		return err
	}

	return nil
}

func createDDRStatus(input domain.CreateDDRStatusInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("ddr_statuses").
		SetMap(squirrel.Eq{
			"request_id": input.RequestID,
			"status_id":  input.StatusID,
			"comments":   input.Comments,
		})
}

func (r *DDRStatusesRepositoryPg) GetOne(ctx context.Context, input domain.GetDDRStatusInput) (*ddrstatuses.DDRStatus, error) {
	dep, err := pgxhelper.NewRL[ddrstatuses.DDRStatus](ddrstatuses.ErrDDRStatusNotFound).GetOne(ctx, r.pg, selectDDRStatus(input))
	if err != nil {
		return nil, err
	}

	return &dep, nil
}

func selectDDRStatus(input domain.GetDDRStatusInput) squirrel.SelectBuilder {
	stmt := ddrstatuses.SelectDDRStatus()

	stmt = stmt.Where(squirrel.Eq{"ddrs.request_id": input.RequestID})

	return stmt
}

func (r *DDRStatusesRepositoryPg) Delete(ctx context.Context, input domain.DeleteDDRStatusInput) error {
	return pgxhelper.Delete(ctx, r.pg, deleteDDRStatus(input))
}

func deleteDDRStatus(input domain.DeleteDDRStatusInput) squirrel.DeleteBuilder {
	return pgxhelper.Builder.
		Delete("ddr_statuses").
		Where(squirrel.Eq{"request_id": input.RequestID})
}
