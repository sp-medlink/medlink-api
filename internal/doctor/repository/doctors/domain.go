package doctors

import (
	"time"

	"github.com/ory/herodot"
)

// swagger:model DoctorProfileInfoForDoctor
type Doctor struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	AvatarPath string    `json:"avatar_path"`
	FirstName  string    `json:"first_name"`
	LastName   string    `json:"last_name"`
	Education  string    `json:"education"`
	Experience string    `json:"experience"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

var (
	ErrDocNotFound = herodot.ErrNotFound.WithReason("DATABASE: Doctor not found")
)
