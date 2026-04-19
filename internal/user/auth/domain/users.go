package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type UsersRepository interface {
	GetOne(ctx context.Context, input GetUserInput) (*User, error)
}

type User struct {
	ID        string    `json:"id"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Roles     []string  `json:"roles"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// HasRole reports whether the user holds the given base role.
func (u *User) HasRole(role string) bool {
	if u == nil {
		return false
	}
	for _, r := range u.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// IsPlatformAdmin is a convenience wrapper for the `admin` base role —
// the Medlink operator who can bypass per-resource ownership checks
// (e.g. orgs_admins rows) at the service layer.
func (u *User) IsPlatformAdmin() bool {
	return u.HasRole("admin")
}

type GetUserInput struct {
	ID string
}

var (
	ErrUserNotFound = herodot.ErrNotFound.WithReason("DATABASE: User not found")
)
