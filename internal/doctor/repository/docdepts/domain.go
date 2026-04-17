package docdepts

import (
	"time"

	"github.com/ory/herodot"
)

// swagger:model DoctorDepartmentInfoForDoctor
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
	IsDeptAdmin           bool      `json:"is_dept_admin"`
	Rating                float64   `json:"rating"`
	IsEnabled             bool      `json:"is_enabled"`
	IsActive              bool      `json:"is_active"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

var (
	ErrDocDepNotFound = herodot.ErrNotFound.WithReason("DATABASE: DoctorDepartment not found")
)
