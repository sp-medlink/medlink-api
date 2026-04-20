package adapters

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/docschedule/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type ApptsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.ApptsRepository = (*ApptsRepositoryPg)(nil)

func NewApptsRepositoryPg(pg *pgxpool.Pool) *ApptsRepositoryPg {
	return &ApptsRepositoryPg{pg: pg}
}

// rowBooked mirrors the narrow projection we use for availability
// maths — only (date, time) are needed, everything else is ignored.
type rowBooked struct {
	Date time.Time
	Time time.Time
}

func (r *ApptsRepositoryPg) GetBookedSlots(ctx context.Context, input domain.GetBookedSlotsInput) ([]domain.BookedSlot, error) {
	stmt := pgxhelper.Builder.Select("a.date", "a.time").
		From("appointments a").
		Where(squirrel.Eq{"a.doctor_dept_id": input.DoctorDepartmentID}).
		// Cancelled and no-show rows vacate their slot. Everything
		// else — scheduled, confirmed, in_progress, completed —
		// still occupies the time and should be subtracted.
		Where(squirrel.NotEq{"a.status": []string{"cancelled", "no_show"}})

	if input.DateFrom != "" {
		stmt = stmt.Where(squirrel.GtOrEq{"a.date": input.DateFrom})
	}
	if input.DateTo != "" {
		stmt = stmt.Where(squirrel.LtOrEq{"a.date": input.DateTo})
	}

	// Use GetMany with a throwaway not-found error since empty is
	// the normal case here.
	rows, err := pgxhelper.NewRL[rowBooked](domain.ErrDocScheduleNotFound).GetMany(ctx, r.pg, stmt)
	if err != nil {
		return nil, err
	}

	out := make([]domain.BookedSlot, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.BookedSlot{Date: row.Date, Time: row.Time})
	}
	return out, nil
}
