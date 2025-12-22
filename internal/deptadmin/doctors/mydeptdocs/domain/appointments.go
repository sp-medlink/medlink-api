package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type AppointmentsRepository interface {
	UpdateStatus(ctx context.Context, tx pgx.Tx, input SetAppointmentStatusInput) error
}

type SetAppointmentStatusInput struct {
	DoctorDepartmentID string
	IsOnSchedule       bool
	DateAndTime        time.Time
}
