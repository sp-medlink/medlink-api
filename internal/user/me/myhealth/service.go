package myhealth

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/internal/user/me/myhealth/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/me/myhealth/domain"
)

type Service interface {
	GetMyHealth(ctx context.Context) (*GetMyHealthResponse, error)
	UpdateMyHealth(ctx context.Context, input UpdateMyHealthInput) error
}

type service struct {
	profiles domain.ProfilesRepository
}

var _ Service = (*service)(nil)

func NewService(opts ...option) *service {
	svc := &service{}
	for _, opt := range opts {
		opt(svc)
	}
	return svc
}

type option func(*service)

func WithPostgres(pg *pgxpool.Pool) option {
	return func(s *service) {
		s.profiles = adapters.NewProfilesRepositoryPg(pg)
	}
}

// ==== Get ====

// swagger:response getMyHealthResponse
type getMyHealthResponseWrapper struct {
	// in: body
	Body GetMyHealthResponse
}

// swagger:model GetMyHealthResponse
type GetMyHealthResponse struct {
	Profile *domain.Profile `json:"profile"`
}

// GetMyHealth returns the caller's health profile, inserting an empty
// row on first read so the UI always gets something bindable.
func (s *service) GetMyHealth(ctx context.Context) (*GetMyHealthResponse, error) {
	userID := auth.GetCurrentUser(ctx).ID

	profile, err := s.profiles.GetByUserID(ctx, userID)
	if err == nil {
		return &GetMyHealthResponse{Profile: profile}, nil
	}
	// Missing → seed a blank row via upsert, then re-fetch.
	profile, err = s.profiles.Upsert(ctx, domain.UpsertInput{UserID: userID})
	if err != nil {
		return nil, err
	}
	return &GetMyHealthResponse{Profile: profile}, nil
}

// ==== Update ====

// swagger:parameters updateMyHealth
type updateMyHealthParamsWrapper struct {
	// in: body
	// required: true
	Body UpdateMyHealthParams
}

// swagger:model
type UpdateMyHealthParams struct {
	BloodType             string   `json:"blood_type"`
	HeightCm              *int     `json:"height_cm"`
	WeightKg              *float64 `json:"weight_kg"`
	Allergies             string   `json:"allergies"`
	ChronicConditions     string   `json:"chronic_conditions"`
	CurrentMedications    string   `json:"current_medications"`
	EmergencyContactName  string   `json:"emergency_contact_name"`
	EmergencyContactPhone string   `json:"emergency_contact_phone"`
	Notes                 string   `json:"notes"`
}

type UpdateMyHealthInput = UpdateMyHealthParams

func (s *service) UpdateMyHealth(ctx context.Context, input UpdateMyHealthInput) error {
	userID := auth.GetCurrentUser(ctx).ID
	_, err := s.profiles.Upsert(ctx, domain.UpsertInput{
		UserID:                userID,
		BloodType:             input.BloodType,
		HeightCm:              input.HeightCm,
		WeightKg:              input.WeightKg,
		Allergies:             input.Allergies,
		ChronicConditions:     input.ChronicConditions,
		CurrentMedications:    input.CurrentMedications,
		EmergencyContactName:  input.EmergencyContactName,
		EmergencyContactPhone: input.EmergencyContactPhone,
		Notes:                 input.Notes,
	})
	return err
}
