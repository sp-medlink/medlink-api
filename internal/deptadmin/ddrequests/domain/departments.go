package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type DepartmentsRepository interface {
	GetOne(ctx context.Context, input GetDepartmentInput) (*Department, error)
}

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

type GetDepartmentInput struct {
	DepartmentID string
}

var (
	ErrDepNotFound = herodot.ErrNotFound.WithReason("DATABASE: Department not found")
)
