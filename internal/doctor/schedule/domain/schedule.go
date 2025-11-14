package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
)

type ScheduleRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateScheduleInput) (string, error)
	GetMany(ctx context.Context, input GetManyScheduleInput) ([]*Schedule, error)
}

// swagger-ui:model DoctorPersonalSchedule
type Schedule struct {
	ID                 string    `json:"id"`
	DoctorDepartmentID string    `json:"doctor_department_id"`
	Weekday            int       `json:"weekday"`
	StartTime          time.Time `json:"start_time"`
	EndTime            time.Time `json:"end_time"`
	IsActive           bool      `json:"is_active"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type CreateScheduleInput struct {
	DoctorDepartmentID string
	Weekday            int
	StartTime          string
	EndTime            string
}

type GetManyScheduleInput struct {
	DoctorDepartmentID string
}

var (
	ErrScheduleExists   = herodot.ErrConflict.WithReason("DATABASE: Schedule exists")
	ErrScheduleNotFound = herodot.ErrNotFound.WithReason("DATABASE: Schedule not found")
)
