package domain

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/user/repository/departments"
)

type DepartmentsRepository interface {
	GetOne(ctx context.Context, input GetDepartmentInput) (*departments.Department, error)
	GetMany(ctx context.Context, input GetManyDepartmentsInput) ([]*departments.Department, error)
}

type GetDepartmentInput struct {
	DepartmentID string
}

type GetManyDepartmentsInput struct {
	OrganizationID string
	IsActive       bool
}
