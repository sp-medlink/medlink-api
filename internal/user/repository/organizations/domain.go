package organizations

import (
	"time"

	"github.com/ory/herodot"
)

// swagger:model OrganizationInfoForUser
type Organization struct {
	ID           string    `json:"id"`
	AvatarPath   string    `json:"avatar_path"`
	Name         string    `json:"name"`
	Address      string    `json:"address"`
	PhoneNumber  string    `json:"phone_number"`
	WorkingHours string    `json:"working_hours"`
	Rating       float64   `json:"rating"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

var (
	ErrOrgNotFound = herodot.ErrNotFound.WithReason("DATABASE: Organization not found")
)
