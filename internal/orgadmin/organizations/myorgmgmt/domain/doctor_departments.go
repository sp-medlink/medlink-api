package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type DoctorDepartmentsRepository interface {
	SetEnabledStatus(ctx context.Context, tx pgx.Tx, input SetDoctorDepartmentEnabledStatusInput) error
}

type SetDoctorDepartmentEnabledStatusInput struct {
	OrganizationID string
	IsEnabled      bool
}
