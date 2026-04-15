package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
)

type DepartmentsRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateDepartmentInput) (string, error)
	GetOne(ctx context.Context, input GetDepartmentInput) (*Department, error)
	GetMany(ctx context.Context, input GetManyDepartmentsInput) ([]*Department, error)
	SetActiveStatus(ctx context.Context, tx pgx.Tx, input SetDepartmentActiveStatusInput) error
	Update(ctx context.Context, input UpdateDepartmentInput) error
	Delete(ctx context.Context, input DeleteDepartmentInput) error
}

// swagger:model DepartmentInfoForOrgAdmin
type Department struct {
	ID               string    `json:"id"`
	OrganizationID   string    `json:"organization_id"`
	OrganizationName string    `json:"organization_name"`
	Name             string    `json:"name"`
	Code             string    `json:"code"`
	IsEnabled        bool      `json:"is_enabled"`
	IsActive         bool      `json:"is_active"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type CreateDepartmentInput struct {
	OrganizationID string
	Name           string
	Code           string
}

type GetDepartmentInput struct {
	DepartmentID string
}

type GetManyDepartmentsInput struct {
	OrganizationID string
}

type SetDepartmentActiveStatusInput struct {
	DepartmentID string
	IsActive     bool
}

type UpdateDepartmentInput struct {
	DepartmentID string
	Name         string
	Code         string
}

type DeleteDepartmentInput struct {
	DepartmentID string
}

var (
	ErrDepExists       = herodot.ErrConflict.WithReason("DATABASE: Department exists")
	ErrDepNotFound     = herodot.ErrNotFound.WithReason("DATABASE: Department not found")
	ErrParentsInactive = herodot.ErrConflict.WithReason("ORG-ADMIN: Parent organization status is inactive")
)
