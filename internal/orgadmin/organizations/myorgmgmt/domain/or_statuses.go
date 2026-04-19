package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/orstatuses"
)

type ORStatusesRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateORStatusInput) error
	GetOne(ctx context.Context, input GetORStatusInput) (*orstatuses.ORStatus, error)
	Delete(ctx context.Context, input DeleteORStatusInput) error
}

type CreateORStatusInput struct {
	RequestID string
	AdminID   string
	StatusID  int
	Comments  string
}

type GetORStatusInput struct {
	RequestID string
}

type DeleteORStatusInput struct {
	RequestID string
}
