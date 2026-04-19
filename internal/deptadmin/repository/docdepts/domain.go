package docdepts

import (
	"time"

	"github.com/ory/herodot"
)

// swagger:model DoctorDepartmentInfoForDeptAdmin
type DoctorDepartment struct {
	DoctorDepartmentID    string    `json:"doctor_department_id"`
	DoctorID              string    `json:"doctor_id"`
	AvatarPath            string    `json:"avatar_path"`
	FirstName             string    `json:"first_name"`
	LastName              string    `json:"last_name"`
	Education             string    `json:"education"`
	Experience            string    `json:"experience"`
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
	ErrIsNotDeptAdmin = herodot.ErrForbidden.WithReason("DEPT-ADMIN: Doctor is not an active department admin")
)
