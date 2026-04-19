package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/organizations/myorgmgmt/domain"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/orstatuses"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type ORStatusesRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.ORStatusesRepository = (*ORStatusesRepositoryPg)(nil)

func NewORStatusesRepositoryPg(pg *pgxpool.Pool) *ORStatusesRepositoryPg {
	return &ORStatusesRepositoryPg{pg: pg}
}

func (r *ORStatusesRepositoryPg) Create(ctx context.Context, tx pgx.Tx, input domain.CreateORStatusInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	err := pgxhelper.Create(ctx, trans, createORStatus(input))
	if err != nil {
		return err
	}

	return nil
}

func createORStatus(input domain.CreateORStatusInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("or_statuses").
		SetMap(squirrel.Eq{
			"request_id": input.RequestID,
			"admin_id":   input.AdminID,
			"status_id":  input.StatusID,
			"comments":   input.Comments,
		})
}

func (r *ORStatusesRepositoryPg) GetOne(ctx context.Context, input domain.GetORStatusInput) (*orstatuses.ORStatus, error) {
	dep, err := pgxhelper.NewRL[orstatuses.ORStatus](orstatuses.ErrORStatusNotFound).GetOne(ctx, r.pg, selectORStatus(input))
	if err != nil {
		return nil, err
	}

	return &dep, nil
}

func selectORStatus(input domain.GetORStatusInput) squirrel.SelectBuilder {
	stmt := orstatuses.SelectORStatus()

	stmt = stmt.Where(squirrel.Eq{"ors.request_id": input.RequestID})

	return stmt
}

func (r *ORStatusesRepositoryPg) Delete(ctx context.Context, input domain.DeleteORStatusInput) error {
	return pgxhelper.Delete(ctx, r.pg, deleteORStatus(input))
}

func deleteORStatus(input domain.DeleteORStatusInput) squirrel.DeleteBuilder {
	return pgxhelper.Builder.
		Delete("or_statuses").
		Where(squirrel.Eq{"request_id": input.RequestID})
}
