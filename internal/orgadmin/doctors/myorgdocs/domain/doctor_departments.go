package domain

import (
	"context"

	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/docdepts"
)

type DoctorDepartmentsRepository interface {
	GetOne(ctx context.Context, input GetDoctorDepartmentInput) (*docdepts.DoctorDepartment, error)
	GetMany(ctx context.Context, input GetManyDoctorDepartmentsInput) ([]*docdepts.DoctorDepartment, error)
	SetAdminStatus(ctx context.Context, input SetDoctorDepartmentAdminStatusInput) error
}

type GetDoctorDepartmentInput struct {
	DoctorDepartmentID string
}

type GetManyDoctorDepartmentsInput struct {
	DepartmentID string
}

type SetDoctorDepartmentAdminStatusInput struct {
	DoctorDepartmentID string
	IsDeptAdmin        bool
}

var (
	ErrDocDepParentsInactive = herodot.ErrConflict.WithReason("ORG-ADMIN: Parent organization/department is inactive")
	ErrDocDepInactive        = herodot.ErrConflict.WithReason("ORG-ADMIN: DoctorDepartment is inactive")
)
