package domain

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/doctor/repository/doctors"
)

type DoctorsRepository interface {
	GetOne(ctx context.Context, input GetDoctorInput) (*doctors.Doctor, error)
}

type GetDoctorInput struct {
	UserID string
}
