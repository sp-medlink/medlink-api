package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/repository/ddrstatuses"
)

type DDRStatusesRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateDDRStatusInput) error
	GetOne(ctx context.Context, input GetDDRStatusInput) (*ddrstatuses.DDRStatus, error)
	Delete(ctx context.Context, input DeleteDDRStatusInput) error
}

type CreateDDRStatusInput struct {
	RequestID string
	StatusID  int
	Comments  string
}

type GetDDRStatusInput struct {
	RequestID string
}

type DeleteDDRStatusInput struct {
	RequestID string
}
