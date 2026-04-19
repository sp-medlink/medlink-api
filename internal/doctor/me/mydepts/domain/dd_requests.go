package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/sp-medlink/medlink-api/internal/doctor/repository/ddrequests"
)

type DDRequestsRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateDDRequestInput) (string, error)
	GetOne(ctx context.Context, input GetDDRequestInput) (*ddrequests.DDRequest, error)
	GetMany(ctx context.Context, input GetManyDDRequestsInput) ([]*ddrequests.DDRequest, error)
	Delete(ctx context.Context, input DeleteDDRequestInput) error
}

type CreateDDRequestInput struct {
	DoctorID              string
	DepartmentID          string
	Position              string
	Description           string
	ApptDurationInMinutes int
}

type GetDDRequestInput struct {
	RequestID string
}

type GetManyDDRequestsInput struct {
	DoctorID string
}

type DeleteDDRequestInput struct {
	RequestID string
}
