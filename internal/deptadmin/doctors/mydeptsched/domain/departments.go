package domain

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/deptadmin/repository/departments"
)

type DepartmentsRepository interface {
	GetOne(ctx context.Context, input GetDepartmentInput) (*departments.Department, error)
}

type GetDepartmentInput struct {
	DepartmentID string
}
