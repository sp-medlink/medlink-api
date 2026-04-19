package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/doctor/repository/docdepts"
)

type DoctorDepartmentsRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateDoctorDepartmentInput) (string, error)
	GetOne(ctx context.Context, input GetDoctorDepartmentInput) (*docdepts.DoctorDepartment, error)
	GetMany(ctx context.Context, input GetManyDoctorsDepartmentsInput) ([]*docdepts.DoctorDepartment, error)
	Update(ctx context.Context, input UpdateDoctorDepartmentInput) error
	Delete(ctx context.Context, input DeleteDoctorDepartmentInput) error
	SetActiveStatus(ctx context.Context, tx pgx.Tx, input SetDoctorDepartmentActiveStatusInput) error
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
