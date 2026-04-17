package departments

import (
	"time"

	"github.com/ory/herodot"
)

// swagger:model DepartmentInfoForDeptAdmin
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

var (
	ErrDepNotFound = herodot.ErrNotFound.WithReason("DATABASE: Department not found")
)
