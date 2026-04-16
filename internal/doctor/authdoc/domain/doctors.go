package domain

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/doctor/models"
)

type DoctorsRepository interface {
	GetOne(ctx context.Context, input GetDoctorInput) (*models.Doctor, error)
}

type GetDoctorInput struct {
	UserID string
}
