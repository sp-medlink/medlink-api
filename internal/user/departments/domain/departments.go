package domain

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/user/models"
)

type DepartmentsRepository interface {
	GetOne(ctx context.Context, input GetDepartmentInput) (*models.Department, error)
	GetMany(ctx context.Context, input GetManyDepartmentsInput) ([]*models.Department, error)
}

type GetDepartmentInput struct {
	DepartmentID string
}

type GetManyDepartmentsInput struct {
	OrganizationID string
	IsActive       bool
}
