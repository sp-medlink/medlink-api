package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type AppointmentsRepository interface {
	GetMany(ctx context.Context, input GetManyAppointmentsInput) ([]*Appointment, error)
}

// swagger-ui:model DoctorAppointmentInfo
type Appointment struct {
	ID                 string    `json:"id"`
	UserID             string    `json:"user_id"`
	DoctorDepartmentID string    `json:"doctor_department_id"`
	DoctorID           string    `json:"doctor_id"`
	FirstName          string    `json:"first_name"`
	LastName           string    `json:"last_name"`
	DepartmentID       string    `json:"department_id"`
	DepartmentName     string    `json:"department_name"`
	OrganizationID     string    `json:"organization_id"`
	OrganizationName   string    `json:"organization_name"`
	Date               time.Time `json:"date"`
	Time               time.Time `json:"time"`
	IsOnSchedule       bool      `json:"is_on_schedule"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type GetManyAppointmentsInput struct {
	DoctorDepartmentID string
	Date               time.Time
}

var (
	ErrAppointmentExists   = herodot.ErrConflict.WithReason("DATABASE: AppointmentID exists")
	ErrAppointmentNotFound = herodot.ErrNotFound.WithReason("DATABASE: AppointmentID not found")
)
