package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type DoctorDepartmentsRepository interface {
	GetOne(ctx context.Context, input GetDoctorDepartmentInput) (*DoctorDepartment, error)
}

type DoctorDepartment struct {
	ID                    string    `json:"id"`
	DoctorID              string    `json:"doctor_id"`
	DepartmentID          string    `json:"department_id"`
	DepartmentName        string    `json:"department_name"`
	OrganizationID        string    `json:"organization_id"`
	OrganizationName      string    `json:"organization_name"`
	Position              string    `json:"position"`
	Description           string    `json:"description"`
	ApptDurationInMinutes int       `json:"appt_duration_in_minutes"`
	Rating                float64   `json:"rating"`
	IsEnabled             bool      `json:"is_enabled"`
	IsActive              bool      `json:"is_active"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

type GetDoctorDepartmentInput struct {
	DoctorDepartmentID string
}

var (
	ErrDocDepNotFound = herodot.ErrNotFound.WithReason("DATABASE: DoctorDepartment not found")
)
