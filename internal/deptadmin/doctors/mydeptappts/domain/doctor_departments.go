package domain

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/deptadmin/models"
)

type DoctorDepartmentsRepository interface {
	GetOne(ctx context.Context, input GetDoctorDepartmentInput) (*models.DoctorDepartment, error)
}

type GetDoctorDepartmentInput struct {
	DoctorDepartmentID string
	DoctorID           string
	DepartmentID       string
}
