package adapters

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/me/myappts/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type SchedulePg struct {
	pg *pgxpool.Pool
}

var _ domain.ScheduleRepository = (*SchedulePg)(nil)

func NewScheduleRepositoryPg(pg *pgxpool.Pool) *SchedulePg {
	return &SchedulePg{pg: pg}
}

// rowSchedule mirrors the `doctors_schedule` row layout exactly so
// pgx can scan by position; we then collapse it into the lean
// `domain.ScheduleSlot` used by the booking guard.
type rowSchedule struct {
	ID                 string
	DoctorDepartmentID string
	Weekday            int
	StartTime          time.Time
	EndTime            time.Time
	IsEnabled          bool
	IsActive           bool
}

func (r *SchedulePg) GetActiveByWeekday(ctx context.Context, input domain.GetScheduleByWeekdayInput) ([]*domain.ScheduleSlot, error) {
	stmt := pgxhelper.Builder.Select(
		"ds.id",
		"ds.doctor_dept_id",
		"ds.weekday",
		"ds.start_time",
		"ds.end_time",
		"ds.is_enabled",
		"ds.is_active",
	).From("doctors_schedule ds").
		Where(squirrel.And{
			squirrel.Eq{"ds.doctor_dept_id": input.DoctorDepartmentID},
			squirrel.Eq{"ds.weekday": input.Weekday},
			squirrel.Eq{"ds.is_active": true},
			squirrel.Eq{"ds.is_enabled": true},
		})

	rows, err := pgxhelper.NewRL[rowSchedule](domain.ErrScheduleSlotNotFound).GetMany(ctx, r.pg, stmt)
	if err != nil {
		return nil, err
	}

	out := make([]*domain.ScheduleSlot, 0, len(rows))
	for _, row := range rows {
		out = append(out, &domain.ScheduleSlot{
			ID:                 row.ID,
			DoctorDepartmentID: row.DoctorDepartmentID,
			Weekday:            row.Weekday,
			StartTime:          row.StartTime.Format("15:04:05"),
			EndTime:            row.EndTime.Format("15:04:05"),
		})
	}
	return out, nil
}
