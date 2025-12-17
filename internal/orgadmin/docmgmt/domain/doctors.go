package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type DoctorsRepository interface {
	GetOne(ctx context.Context, input GetDoctorInput) (*Doctor, error)
	GetMany(ctx context.Context, input GetManyDoctorsInput) ([]*Doctor, error)
	Delete(ctx context.Context, input DeleteDoctorInput) error
}

// swagger:model DoctorInfoForOrgAdmin
type Doctor struct {
	DoctorDepartmentID string    `json:"doctor_department_id"`
	DoctorID           string    `json:"doctor_id"`
	AvatarPath         string    `json:"avatar_path"`
	FirstName          string    `json:"first_name"`
	LastName           string    `json:"last_name"`
	Experience         string    `json:"experience"`
	DepartmentID       string    `json:"department_id"`
	DepartmentName     string    `json:"department_name"`
	OrganizationID     string    `json:"organization_id"`
	OrganizationName   string    `json:"organization_name"`
	Position           string    `json:"position"`
	Description        string    `json:"description"`
	Rating             float64   `json:"rating"`
	IsActive           bool      `json:"is_active"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type GetDoctorInput struct {
	DoctorDepartmentID string
}

type GetManyDoctorsInput struct {
	DepartmentID string
}

type DeleteDoctorInput struct {
	DoctorDepartmentID string
}

var (
	ErrDoctorNotFound = herodot.ErrNotFound.WithReason("DATABASE: Doctor not found")
)
