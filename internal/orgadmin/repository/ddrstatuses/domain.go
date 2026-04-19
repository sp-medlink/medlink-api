package ddrstatuses

import (
	"time"

	"github.com/ory/herodot"
)

// swagger:model DDRStatusInfoForDoctor
type DDRStatus struct {
	RequestID string    `json:"request_id"`
	Status    string    `json:"status"`
	Comments  string    `json:"comments"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

var (
	ErrDDRStatusNotFound = herodot.ErrNotFound.WithReason("DATABASE: DDRStatus not found")
)
