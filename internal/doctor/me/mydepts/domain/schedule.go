package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type ScheduleRepository interface {
	UpdateStatus(ctx context.Context, tx pgx.Tx, input SetScheduleStatusInput) error
}

type SetScheduleStatusInput struct {
	DoctorDepartmentID string
	IsActive           bool
}
