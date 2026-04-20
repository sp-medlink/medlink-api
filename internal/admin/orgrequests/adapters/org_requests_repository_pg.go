package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/admin/orgrequests/domain"
	"github.com/sp-medlink/medlink-api/internal/admin/repository/orgrequests"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type OrgRequestsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.OrgRequestsRepository = (*OrgRequestsRepositoryPg)(nil)

func NewOrgRequestsRepositoryPg(pg *pgxpool.Pool) *OrgRequestsRepositoryPg {
	return &OrgRequestsRepositoryPg{pg: pg}
}

func (r *OrgRequestsRepositoryPg) Create(ctx context.Context, tx pgx.Tx, input domain.CreateOrgRequestInput) (string, error) {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	docDeptId, err := pgxhelper.CreateReturning[string](ctx, trans, createOrgRequest(input))
	if err != nil {
		return "", err
	}

	return docDeptId, nil
}

func createOrgRequest(input domain.CreateOrgRequestInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("org_requests").
		SetMap(squirrel.Eq{
			"user_id":       input.UserID,
			"avatar_path":   input.AvatarPath,
			"name":          input.Name,
			"uin":           input.UIN,
			"address":       input.Address,
			"phone_number":  input.PhoneNumber,
			"launch_date":   input.LaunchDate,
			"working_hours": input.WorkingHours,
		}).Suffix("RETURNING id")
}

func (r *OrgRequestsRepositoryPg) GetOne(ctx context.Context, tx pgx.Tx, input domain.GetOrgRequestInput) (*orgrequests.OrgRequest, error) {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	dep, err := pgxhelper.NewRL[orgrequests.OrgRequest](orgrequests.ErrOrgRequestNotFound).GetOne(ctx, trans, selectOrgRequest(input))
	if err != nil {
		return nil, err
	}

	return &dep, nil
}

func selectOrgRequest(input domain.GetOrgRequestInput) squirrel.SelectBuilder {
	stmt := orgrequests.SelectOrgRequest()

	stmt = stmt.Where(squirrel.Eq{"orq.id": input.RequestID})

	return stmt
}

func (r *OrgRequestsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyOrgRequestsInput) ([]*orgrequests.OrgRequest, error) {
	deps, err := pgxhelper.NewRL[orgrequests.OrgRequest](orgrequests.ErrOrgRequestNotFound).GetMany(ctx, r.pg, selectManyOrgRequests(input))
	if err != nil {
		return nil, err
	}

	return deps, nil
}

func selectManyOrgRequests(input domain.GetManyOrgRequestsInput) squirrel.SelectBuilder {
	stmt := orgrequests.SelectOrgRequest()

	stmt = stmt.Where(squirrel.Eq{"orq.user_id": input.UserID})

	return stmt
}

func (r *OrgRequestsRepositoryPg) Delete(ctx context.Context, input domain.DeleteOrgRequestInput) error {
	return pgxhelper.Delete(ctx, r.pg, deleteOrgRequest(input))
}

func deleteOrgRequest(input domain.DeleteOrgRequestInput) squirrel.DeleteBuilder {
	return pgxhelper.Builder.
		Delete("org_requests").
		Where(squirrel.Eq{"id": input.RequestID})
}
