package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type ScheduleRepository interface {
	GetMany(ctx context.Context, input GetManyScheduleInput) ([]*Schedule, error)
}

// swagger:model DoctorScheduleInfoForDeptAdmin
type Schedule struct {
	ID                 string    `json:"id"`
	DoctorDepartmentID string    `json:"doctor_department_id"`
	Weekday            int       `json:"weekday"`
	StartTime          time.Time `json:"start_time"`
	EndTime            time.Time `json:"end_time"`
	IsEnabled          bool      `json:"is_enabled"`
	IsActive           bool      `json:"is_active"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type GetManyScheduleInput struct {
	DoctorDepartmentID string
	OrderBy            string
}

var (
	ErrScheduleExists   = herodot.ErrConflict.WithReason("DATABASE: Schedule exists")
	ErrScheduleNotFound = herodot.ErrNotFound.WithReason("DATABASE: Schedule not found")
)
