package adapters

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/doctors/mydeptdocs/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type ScheduleRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.ScheduleRepository = (*ScheduleRepositoryPg)(nil)

func NewScheduleRepositoryPg(pg *pgxpool.Pool) *ScheduleRepositoryPg {
	return &ScheduleRepositoryPg{pg: pg}
}

func (r *ScheduleRepositoryPg) UpdateStatus(ctx context.Context, tx pgx.Tx, input domain.SetScheduleStatusInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	return pgxhelper.Update(ctx, trans, setScheduleStatus(input))
}

func setScheduleStatus(input domain.SetScheduleStatusInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("doctors_schedule").
		SetMap(squirrel.Eq{
			"is_active":  input.IsActive,
			"updated_at": time.Now(),
		}).Where(squirrel.And{
		squirrel.Eq{"doctor_dept_id": input.DoctorDepartmentID},
		squirrel.NotEq{"is_active": input.IsActive},
	})
}
