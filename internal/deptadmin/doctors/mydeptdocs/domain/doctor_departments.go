package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/repository/docdepts"
)

type DoctorDepartmentsRepository interface {
	GetOne(ctx context.Context, input GetDoctorDepartmentInput) (*docdepts.DoctorDepartment, error)
	GetMany(ctx context.Context, input GetManyDoctorDepartmentsInput) ([]*docdepts.DoctorDepartment, error)
	Delete(ctx context.Context, input DeleteDoctorDepartmentInput) error
	SetActiveStatus(ctx context.Context, tx pgx.Tx, input SetDoctorDepartmentActiveStatusInput) error
}

type GetDoctorDepartmentInput struct {
	DoctorDepartmentID string
	DoctorID           string
	DepartmentID       string
}

type GetManyDoctorDepartmentsInput struct {
	DepartmentID string
}

type DeleteDoctorDepartmentInput struct {
	DoctorDepartmentID string
}

type SetDoctorDepartmentActiveStatusInput struct {
	DoctorDepartmentID string
	IsActive           bool
}

var (
	ErrDocDeptParentsInactive   = herodot.ErrConflict.WithReason("DEPT-ADMIN: Parent department/organization is inactive")
	ErrInvalidUpdOrPatchAttempt = herodot.ErrConflict.WithReason("DEPT-ADMIN: Attempt to update/patch own doctor department profile")
)
