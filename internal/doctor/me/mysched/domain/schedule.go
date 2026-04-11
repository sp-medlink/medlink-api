package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
)

type ScheduleRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateScheduleInput) error
	GetMany(ctx context.Context, input GetManyScheduleInput) ([]*Schedule, error)
	GetOne(ctx context.Context, input GetScheduleInput) (*Schedule, error)
	Update(ctx context.Context, input UpdateScheduleInput) error
	Delete(ctx context.Context, input DeleteScheduleInput) error
	SetActiveStatus(ctx context.Context, tx pgx.Tx, input SetScheduleActiveStatusInput) error
}

// swagger:model MyScheduleInfoForDoctor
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

type CreateScheduleInput struct {
	DoctorDepartmentID string
	Weekday            int
	StartTime          string
	EndTime            string
}

type GetManyScheduleInput struct {
	DoctorDepartmentID string
	OrderBy            string
}

type GetScheduleInput struct {
	ScheduleID string
}

type UpdateScheduleInput struct {
	ScheduleID string
	Weekday    int
	StartTime  string
	EndTime    string
}

type DeleteScheduleInput struct {
	ScheduleID string
}

type SetScheduleActiveStatusInput struct {
	ScheduleID string
	IsActive   bool
}

var (
	ErrScheduleExists   = herodot.ErrConflict.WithReason("DATABASE: Schedule exists")
	ErrParentsInactive  = herodot.ErrConflict.WithReason("DATABASE: Parent organization/department/doctor is inactive")
	ErrScheduleNotFound = herodot.ErrNotFound.WithReason("DATABASE: Schedule not found")
)
