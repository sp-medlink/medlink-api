package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
)

type DepartmentsRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateDoctorDepartmentInput) (string, error)
	GetOne(ctx context.Context, input GetDoctorDepartmentInput) (*Department, error)
	GetMany(ctx context.Context, input GetManyDoctorsDepartmentsInput) ([]*Department, error)
}

// swagger-ui:model DoctorDepartment
type Department struct {
	ID               string    `json:"id"`
	DepartmentID     string    `json:"department_id"`
	DepartmentName   string    `json:"department_name"`
	OrganizationID   string    `json:"organization_id"`
	OrganizationName string    `json:"organization_name"`
	Position         string    `json:"position"`
	Description      string    `json:"description"`
	Rating           float64   `json:"rating"`
	IsActive         bool      `json:"is_active"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type CreateDoctorDepartmentInput struct {
	DoctorID     string
	DepartmentID string
	Position     string
	Description  string
}

type GetDoctorDepartmentInput struct {
	DoctorDepartmentID string
}

type GetManyDoctorsDepartmentsInput struct {
	DoctorID string
	IsActive bool
}

var (
	ErrDocDepExists   = herodot.ErrConflict.WithReason("DATABASE: Doctor_Department exists")
	ErrDocDepNotFound = herodot.ErrNotFound.WithReason("DATABASE: Doctor_Department not found")
)
