package domain

import (
	"context"

	"github.com/ory/herodot"
)

// ScheduleRepository exposes the minimum read access needed by the
// booking guard. Separate from the doctor's full docschedule module —
// we only want weekday-scoped active slots here, not the whole CRUD
// surface.
type ScheduleRepository interface {
	GetActiveByWeekday(ctx context.Context, input GetScheduleByWeekdayInput) ([]*ScheduleSlot, error)
}

type ScheduleSlot struct {
	ID                 string
	DoctorDepartmentID string
	Weekday            int
	// StartTime / EndTime are normalised to "HH:MM:SS" for string
	// comparison with inbound request times. pg scans TIME into a
	// `time.Time` with the epoch date; the adapter formats it for us.
	StartTime string
	EndTime   string
}

type GetScheduleByWeekdayInput struct {
	DoctorDepartmentID string
	Weekday            int
}

var (
	ErrScheduleSlotNotFound = herodot.ErrNotFound.WithReason("DATABASE: Schedule slot not found")
)
