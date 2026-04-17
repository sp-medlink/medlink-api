package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/repository/docdepts"
)

type DoctorDepartmentsRepository interface {
	GetOne(ctx context.Context, input GetDoctorDepartmentInput) (*docdepts.DoctorDepartment, error)
	SetEnabledStatus(ctx context.Context, tx pgx.Tx, input SetDoctorDepartmentEnabledStatusInput) error
}

type GetDoctorDepartmentInput struct {
	DoctorDepartmentID string
	DoctorID           string
	DepartmentID       string
}

type SetDoctorDepartmentEnabledStatusInput struct {
	DepartmentID string
	IsEnabled    bool
}
