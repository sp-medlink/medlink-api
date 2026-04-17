package orgadmins

import (
	"time"

	"github.com/ory/herodot"
)

// swagger:model OrgAdminInfoForOrgAdmin
type OrgAdmin struct {
	OrganizationID  string    `json:"organization_id"`
	AdminUserID     string    `json:"admin_user_id"`
	AdminAvatarPath string    `json:"admin_avatar_path"`
	AdminFirstName  string    `json:"admin_first_name"`
	AdminLastName   string    `json:"admin_last_name"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

var (
	ErrOrgAdminNotFound = herodot.ErrNotFound.WithReason("DATABASE: OrgAdmin not found")
)
