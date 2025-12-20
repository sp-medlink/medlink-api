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
	DoctorDepartmentID   string    `json:"doctor_department_id"`
	DoctorID             string    `json:"doctor_id"`
	DoctorAvatarPath     string    `json:"doctor_avatar_path"`
	DoctorFirstName      string    `json:"doctor_first_name"`
	DoctorLastName       string    `json:"doctor_last_name"`
	DepartmentID         string    `json:"department_id"`
	DepartmentName       string    `json:"department_name"`
	OrganizationID       string    `json:"organization_id"`
	OrganizationName     string    `json:"organization_name"`
	Position             string    `json:"position"`
	Description          string    `json:"description"`
	Rating               float64   `json:"rating"`
	IsDeptAdmin          bool      `json:"is_dept_admin"`
	IsActive             bool      `json:"is_active"`
	DepartmentIsActive   bool      `json:"department_is_active"`
	OrganizationIsActive bool      `json:"organization_is_active"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type GetDoctorDepartmentInput struct {
	DoctorDepartmentID string
}

var (
	ErrDocDepNotFound = herodot.ErrNotFound.WithReason("DATABASE: DoctorDepartment not found")
)
