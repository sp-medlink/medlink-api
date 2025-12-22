package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
)

type DoctorDepartmentsRepository interface {
	GetOne(ctx context.Context, input GetDoctorDepartmentInput) (*DoctorDepartment, error)
	GetMany(ctx context.Context, input GetManyDoctorDepartmentsInput) ([]*DoctorDepartment, error)
	UpdateActiveStatus(ctx context.Context, tx pgx.Tx, input SetDoctorDepartmentActiveStatusInput) error
}

// swagger:model DoctorDepartmentInfoForDeptAdmin
type DoctorDepartment struct {
	DoctorDepartmentID   string    `json:"doctor_department_id"`
	DoctorID             string    `json:"doctor_id"`
	AvatarPath           string    `json:"avatar_path"`
	FirstName            string    `json:"first_name"`
	LastName             string    `json:"last_name"`
	Education            string    `json:"education"`
	Experience           string    `json:"experience"`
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

type GetManyDoctorDepartmentsInput struct {
	DepartmentID string
}

type SetDoctorDepartmentActiveStatusInput struct {
	DoctorDepartmentID string
	IsActive           bool
}

var (
	ErrDocDepNotFound = herodot.ErrNotFound.WithReason("DATABASE: DoctorDepartment not found")
)
