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

type ScheduleRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.ScheduleRepository = (*ScheduleRepositoryPg)(nil)

func NewScheduleRepositoryPg(pg *pgxpool.Pool) *ScheduleRepositoryPg {
	return &ScheduleRepositoryPg{pg: pg}
}

func (r *ScheduleRepositoryPg) SetEnabledStatus(ctx context.Context, tx pgx.Tx, input domain.SetScheduleEnabledStatusInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	return pgxhelper.Update(ctx, trans, setScheduleEnabledStatus(input))
}

func setScheduleEnabledStatus(input domain.SetScheduleEnabledStatusInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("doctors_schedule ds").
		SetMap(squirrel.Eq{
			"is_enabled": input.IsEnabled,
			"updated_at": time.Now(),
		}).
		Suffix("FROM doctors_departments dd JOIN departments d ON d.id = dd.department_id WHERE dd.id = ds.doctor_dept_id AND d.org_id = ?",
			input.OrganizationID,
		)
}
