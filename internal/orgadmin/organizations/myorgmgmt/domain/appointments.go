package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type AppointmentsRepository interface {
	SetEnabledStatus(ctx context.Context, tx pgx.Tx, input SetAppointmentEnabledStatusInput) error
}

type SetAppointmentEnabledStatusInput struct {
	OrganizationID  string
	IsEnabled       bool
	FromDateAndTime time.Time
}
