package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type ScheduleRepository interface {
	SetEnabledStatus(ctx context.Context, tx pgx.Tx, input SetScheduleEnabledStatusInput) error
}

type SetScheduleEnabledStatusInput struct {
	DoctorDepartmentID string
	IsEnabled          bool
}
