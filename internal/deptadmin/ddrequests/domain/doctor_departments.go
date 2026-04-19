package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
)

type DoctorDepartmentsRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateDoctorDepartmentInput) (string, error)
}

type CreateDoctorDepartmentInput struct {
	DoctorID              string
	DepartmentID          string
	Position              string
	Description           string
	ApptDurationInMinutes int
}

type GetDoctorDepartmentInput struct {
	DoctorDepartmentID string
	DoctorID           string
	DepartmentID       string
}

type GetManyDoctorsDepartmentsInput struct {
	DoctorID string
}

type UpdateDoctorDepartmentInput struct {
	DoctorDepartmentID    string
	Position              string
	Description           string
	ApptDurationInMinutes int
}

type DeleteDoctorDepartmentInput struct {
	DoctorDepartmentID string
}

type SetDoctorDepartmentActiveStatusInput struct {
	DoctorDepartmentID string
	IsActive           bool
}

var (
	ErrDocDepExists           = herodot.ErrConflict.WithReason("DATABASE: DoctorDepartment exists")
	ErrDocDeptParentsInactive = herodot.ErrConflict.WithReason("DOCTOR: Parent organization/department is inactive")
)
