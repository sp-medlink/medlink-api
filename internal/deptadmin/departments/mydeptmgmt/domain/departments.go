package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/repository/departments"
)

type DepartmentsRepository interface {
	GetOne(ctx context.Context, input GetDepartmentInput) (*departments.Department, error)
	SetActiveStatus(ctx context.Context, tx pgx.Tx, input SetDepartmentActiveStatusInput) error
	Update(ctx context.Context, input UpdateDepartmentInput) error
}

type CreateDepartmentInput struct {
	OrganizationID string
	Name           string
	Code           string
}

type GetDepartmentInput struct {
	DepartmentID string
}

type GetManyDepartmentsInput struct {
	OrganizationID string
}

type SetDepartmentActiveStatusInput struct {
	DepartmentID string
	IsActive     bool
}

type UpdateDepartmentInput struct {
	DepartmentID string
	Name         string
	Code         string
}

type DeleteDepartmentInput struct {
	DepartmentID string
}

var (
	ErrDeptParentsInactive = herodot.ErrConflict.WithReason("DEPT-ADMIN: Parent organization is inactive")
)
