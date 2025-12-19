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
	UpdateStatus(ctx context.Context, tx pgx.Tx, input SetScheduleStatusInput) error
}

// swagger:model MyScheduleInfoForDoctor
type Schedule struct {
	ID                       string    `json:"id"`
	DoctorDepartmentID       string    `json:"doctor_department_id"`
	DoctorDepartmentIsActive bool      `json:"doctor_department_is_active"`
	DepartmentIsActive       bool      `json:"department_is_active"`
	OrganizationIsActive     bool      `json:"organization_is_active"`
	Weekday                  int       `json:"weekday"`
	StartTime                time.Time `json:"start_time"`
	EndTime                  time.Time `json:"end_time"`
	IsActive                 bool      `json:"is_active"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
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

type SetScheduleStatusInput struct {
	ScheduleID string
	IsActive   bool
}

var (
	ErrScheduleExists   = herodot.ErrConflict.WithReason("DATABASE: Schedule exists")
	ErrScheduleNotFound = herodot.ErrNotFound.WithReason("DATABASE: Schedule not found")
)
