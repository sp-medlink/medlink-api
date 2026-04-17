package domain

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/user/repository/docdepts"
)

type DoctorDepartmentsRepository interface {
	GetOne(ctx context.Context, input GetDoctorDepartmentInput) (*docdepts.DoctorDepartment, error)
	GetMany(ctx context.Context, input GetManyDoctorDepartmentsInput) ([]*docdepts.DoctorDepartment, error)
}

type GetDoctorDepartmentInput struct {
	DoctorDepartmentID string
}

type GetManyDoctorDepartmentsInput struct {
	DepartmentID string
	IsActive     bool
	DoctorID     string
}
