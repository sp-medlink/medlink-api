package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type DoctorsScheduleRepository interface {
	GetMany(ctx context.Context, input GetManyDoctorsScheduleInput) ([]*DoctorSchedule, error)
}

// swagger-ui:model
type DoctorSchedule struct {
	ID                 string    `json:"id"`
	DoctorDepartmentID string    `json:"doctor_department_id"`
	Weekday            int       `json:"weekday"`
	StartTime          time.Time `json:"start_time"`
	EndTime            time.Time `json:"end_time"`
	IsActive           bool      `json:"is_active"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type GetManyDoctorsScheduleInput struct {
	DoctorDepartmentID string
}

var (
	ErrScheduleExists   = herodot.ErrConflict.WithReason("DATABASE: Doctor_Schedule exists")
	ErrScheduleNotFound = herodot.ErrNotFound.WithReason("DATABASE: Doctor_Schedule not found")
)
