package adapters

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/organizations/myorgmgmt/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type DepartmentsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.DepartmentsRepository = (*DepartmentsRepositoryPg)(nil)

func NewDepartmentsRepositoryPg(pg *pgxpool.Pool) *DepartmentsRepositoryPg {
	return &DepartmentsRepositoryPg{pg: pg}
}

func (r *DepartmentsRepositoryPg) SetEnabledStatus(ctx context.Context, tx pgx.Tx, input domain.SetDepartmentEnabledStatusInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	return pgxhelper.Update(ctx, trans, setDepartmentEnabledStatus(input))
}

func setDepartmentEnabledStatus(input domain.SetDepartmentEnabledStatusInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("departments").
		SetMap(squirrel.Eq{
			"is_enabled": input.IsEnabled,
			"updated_at": time.Now(),
		}).
		Where(squirrel.Eq{"org_id": input.OrganizationID})
}
