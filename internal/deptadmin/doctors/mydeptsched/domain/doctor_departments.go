package domain

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/deptadmin/repository/docdepts"
)

type DoctorDepartmentsRepository interface {
	GetOne(ctx context.Context, input GetDoctorDepartmentInput) (*docdepts.DoctorDepartment, error)
}

type GetDoctorDepartmentInput struct {
	DoctorDepartmentID string
	DoctorID           string
	DepartmentID       string
}
