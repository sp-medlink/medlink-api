package domain

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/admin/repository/departments"
)

type DepartmentsRepository interface {
	GetOne(ctx context.Context, input GetDepartmentInput) (*departments.Department, error)
	GetMany(ctx context.Context, input GetManyDepartmentsInput) ([]*departments.Department, error)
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

type SetDepartmentStatusInput struct {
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
