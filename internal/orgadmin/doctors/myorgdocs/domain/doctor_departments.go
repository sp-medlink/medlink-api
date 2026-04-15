package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type DoctorDepartmentsRepository interface {
	GetOne(ctx context.Context, input GetDoctorDepartmentInput) (*DoctorDepartment, error)
	GetMany(ctx context.Context, input GetManyDoctorDepartmentsInput) ([]*DoctorDepartment, error)
	SetAdminStatus(ctx context.Context, input SetDoctorDepartmentAdminStatusInput) error
}

// swagger:model DoctorDepartmentInfoForOrgAdmin
type DoctorDepartment struct {
	DoctorDepartmentID    string    `json:"doctor_department_id"`
	DoctorUserID          string    `json:"doctor_user_id"`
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
	Rating                float64   `json:"rating"`
	IsDeptAdmin           bool      `json:"is_dept_admin"`
	IsEnabled             bool      `json:"is_enabled"`
	IsActive              bool      `json:"is_active"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

type GetDoctorDepartmentInput struct {
	DoctorDepartmentID string
}

type GetManyDoctorDepartmentsInput struct {
	DepartmentID string
}

type SetDoctorDepartmentAdminStatusInput struct {
	DoctorDepartmentID string
	IsDeptAdmin        bool
}

var (
	ErrDocDepNotFound  = herodot.ErrNotFound.WithReason("DATABASE: DoctorDepartment not found")
	ErrParentsInactive = herodot.ErrConflict.WithReason("ORG-ADMIN: Parent organization/department status is inactive")
	ErrDocDepInactive  = herodot.ErrConflict.WithReason("ORG-ADMIN: DoctorDepartment status is inactive")
)
