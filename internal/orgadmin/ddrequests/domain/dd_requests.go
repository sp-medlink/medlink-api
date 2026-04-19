package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/ddrequests"
)

type DDRequestsRepository interface {
	GetOne(ctx context.Context, tx pgx.Tx, input GetDDRequestInput) (*ddrequests.DDRequest, error)
	GetMany(ctx context.Context, input GetManyDDRequestsInput) ([]*ddrequests.DDRequest, error)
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
	OrganizationID string
}

type DeleteDDRequestInput struct {
	RequestID string
}
