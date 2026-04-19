package ddrequests

import (
	"time"

	"github.com/ory/herodot"
)

// swagger:model DDRequestInfoForDoctor
type DDRequest struct {
	ID                    string    `json:"id"`
	DoctorID              string    `json:"doctor_id"`
	AvatarPath            string    `json:"avatar_path"`
	FirstName             string    `json:"first_name"`
	LastName              string    `json:"last_name"`
	DepartmentID          string    `json:"department_id"`
	DepartmentName        string    `json:"department_name"`
	OrganizationID        string    `json:"organization_id"`
	OrganizationName      string    `json:"organization_name"`
	Position              string    `json:"position"`
	Description           string    `json:"description"`
	ApptDurationInMinutes int       `json:"appt_duration_in_minutes"`
	Status                string    `json:"status"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

var (
	ErrDDRequestNotFound = herodot.ErrNotFound.WithReason("DATABASE: DDRequest not found")
)
