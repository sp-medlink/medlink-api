package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type DepartmentsRepository interface {
	SetEnabledStatus(ctx context.Context, tx pgx.Tx, input SetDepartmentEnabledStatusInput) error
}

type SetDepartmentEnabledStatusInput struct {
	OrganizationID string
	IsEnabled      bool
}
