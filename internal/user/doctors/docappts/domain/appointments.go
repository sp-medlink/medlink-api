package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type AppointmentsRepository interface {
	GetMany(ctx context.Context, input GetManyAppointmentsInput) ([]*Appointment, error)
}

// swagger:model DoctorAppointmentInfoForUser
type Appointment struct {
	DoctorDepartmentID string    `json:"doctor_department_id"`
	Date               time.Time `json:"date"`
	Time               time.Time `json:"time"`
	IsOnSchedule       bool      `json:"is_on_schedule"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type GetManyAppointmentsInput struct {
	DoctorDepartmentID string
	Date               time.Time
	OrderBy            string
}

var (
	ErrApptNotFound = herodot.ErrNotFound.WithReason("DATABASE: Appointment not found")
)
