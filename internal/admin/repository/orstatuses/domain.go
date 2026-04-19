package orstatuses

import (
	"time"

	"github.com/ory/herodot"
)

// swagger:model ORStatusInfoForDoctor
type ORStatus struct {
	RequestID string    `json:"request_id"`
	Status    string    `json:"status"`
	Comments  string    `json:"comments"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

var (
	ErrORStatusNotFound = herodot.ErrNotFound.WithReason("DATABASE: ORStatus not found")
)
