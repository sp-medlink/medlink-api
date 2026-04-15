package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
)

type DoctorDepartmentsRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateDoctorDepartmentInput) (string, error)
	GetOne(ctx context.Context, input GetDoctorDepartmentInput) (*DoctorDepartment, error)
	GetMany(ctx context.Context, input GetManyDoctorsDepartmentsInput) ([]*DoctorDepartment, error)
	Update(ctx context.Context, input UpdateDoctorDepartmentInput) error
	Delete(ctx context.Context, input DeleteDoctorDepartmentInput) error
	SetActiveStatus(ctx context.Context, tx pgx.Tx, input SetDoctorDepartmentActiveStatusInput) error
}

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
	Rating                float64   `json:"rating"`
	IsDeptAdmin           bool      `json:"is_dept_admin"`
	IsEnabled             bool      `json:"is_enabled"`
	IsActive              bool      `json:"is_active"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

type CreateDoctorDepartmentInput struct {
	DoctorID              string
	DepartmentID          string
	Position              string
	Description           string
	ApptDurationInMinutes int
}

type GetDoctorDepartmentInput struct {
	DoctorDepartmentID string
}

type GetManyDoctorsDepartmentsInput struct {
	DoctorID string
}

type UpdateDoctorDepartmentInput struct {
	DoctorDepartmentID    string
	Position              string
	Description           string
	ApptDurationInMinutes int
}

type DeleteDoctorDepartmentInput struct {
	DoctorDepartmentID string
}

type SetDoctorDepartmentActiveStatusInput struct {
	DoctorDepartmentID string
	IsActive           bool
}

type SetDoctorDepartmentAdminStatusInput struct {
	DoctorDepartmentID string
	IsDeptAdmin        bool
}

var (
	ErrDocDepExists    = herodot.ErrConflict.WithReason("DATABASE: DoctorDepartment exists")
	ErrParentsInactive = herodot.ErrConflict.WithReason("DOCTOR: Parent organization/department is inactive")
	ErrDocDepNotFound  = herodot.ErrNotFound.WithReason("DATABASE: DoctorDepartment not found")
)
