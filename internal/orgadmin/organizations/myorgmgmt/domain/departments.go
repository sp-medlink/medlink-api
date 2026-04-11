package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
)

type DepartmentsRepository interface {
	GetOne(ctx context.Context, input GetDepartmentInput) (*Department, error)
	SetEnabledStatus(ctx context.Context, tx pgx.Tx, input SetDepartmentEnabledStatusInput) error
}

type Department struct {
	ID               string    `json:"id"`
	OrganizationID   string    `json:"organization_id"`
	OrganizationName string    `json:"organization_name"`
	Name             string    `json:"name"`
	Code             string    `json:"code"`
	IsActive         bool      `json:"is_active"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type GetDepartmentInput struct {
	DepartmentID string
}

type SetDepartmentEnabledStatusInput struct {
	OrganizationID string
	IsEnabled      bool
}

var (
	ErrDepNotFound = herodot.ErrNotFound.WithReason("DATABASE: Department not found")
)
