package domain

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/deptadmin/models"
)

type DepartmentsRepository interface {
	GetOne(ctx context.Context, input GetDepartmentInput) (*models.Department, error)
}

type GetDepartmentInput struct {
	DepartmentID string
}
