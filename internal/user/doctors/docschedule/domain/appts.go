package domain

import (
	"context"
	"time"
)

// ApptsRepository exposes just enough of the `appointments` table to
// compute free slots. Scoped intentionally narrow so this module
// doesn't accidentally become a second copy of myappts.
type ApptsRepository interface {
	GetBookedSlots(ctx context.Context, input GetBookedSlotsInput) ([]BookedSlot, error)
}

type GetBookedSlotsInput struct {
	DoctorDepartmentID string
	DateFrom           string
	DateTo             string
}

// BookedSlot is a (date, time) pair of an appointment that still
// occupies a slot — cancelled / no_show rows are excluded so a
// cancelled booking frees its time up immediately.
type BookedSlot struct {
	Date time.Time
	Time time.Time
}
