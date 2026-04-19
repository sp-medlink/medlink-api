package orgrequests

import (
	"time"

	"github.com/ory/herodot"
)

// swagger:model OrgRequestInfoForOrgAdmin
type OrgRequest struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	AvatarPath   string    `json:"avatar_path"`
	Name         string    `json:"name"`
	UIN          string    `json:"uin"`
	Address      string    `json:"address"`
	PhoneNumber  string    `json:"phone_number"`
	LaunchDate   time.Time `json:"launch_date"`
	WorkingHours string    `json:"working_hours"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

var (
	ErrOrgRequestNotFound = herodot.ErrNotFound.WithReason("DATABASE: OrgRequest not found")
)
