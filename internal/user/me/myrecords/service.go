package myrecords

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/internal/user/me/myrecords/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/me/myrecords/domain"
)

type Service interface {
	GetEncounterByAppointment(ctx context.Context, input GetByApptInput) (*GetEncounterResponse, error)
	GetPrescriptionsByAppointment(ctx context.Context, input GetByApptInput) (*GetPrescriptionsResponse, error)
	GetAllPrescriptions(ctx context.Context, input GetAllPrescriptionsInput) (*GetPrescriptionsResponse, error)
}

type service struct {
	encounters    domain.EncountersRepository
	prescriptions domain.PrescriptionsRepository
	appts         domain.AppointmentsRepository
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
		s.encounters = adapters.NewEncountersPg(pg)
		s.prescriptions = adapters.NewPrescriptionsPg(pg)
		s.appts = adapters.NewApptsPg(pg)
	}
}

type GetByApptInput struct {
	AppointmentID string `json:"appointment_id"`
}

// swagger:response getEncounterResponseForUser
type getEncounterResponseWrapper struct {
	// in: body
	Body GetEncounterResponse
}

// swagger:model GetEncounterResponseForUser
type GetEncounterResponse struct {
	Encounter *domain.Encounter `json:"encounter"`
}

func (s *service) GetEncounterByAppointment(ctx context.Context, input GetByApptInput) (*GetEncounterResponse, error) {
	owned, err := s.appts.OwnedByUser(ctx, auth.GetCurrentUser(ctx).ID, input.AppointmentID)
	if err != nil {
		return nil, err
	}
	if !owned {
		return nil, domain.ErrApptNotOwned
	}
	enc, err := s.encounters.GetByAppointment(ctx, input.AppointmentID)
	if err != nil {
		return nil, err
	}
	return &GetEncounterResponse{Encounter: enc}, nil
}

// swagger:response getPrescriptionsResponseForUser
type getPrescriptionsResponseWrapper struct {
	// in: body
	Body GetPrescriptionsResponse
}

// swagger:model GetPrescriptionsResponseForUser
type GetPrescriptionsResponse struct {
	Prescriptions []*domain.Prescription `json:"prescriptions"`
}

func (s *service) GetPrescriptionsByAppointment(ctx context.Context, input GetByApptInput) (*GetPrescriptionsResponse, error) {
	owned, err := s.appts.OwnedByUser(ctx, auth.GetCurrentUser(ctx).ID, input.AppointmentID)
	if err != nil {
		return nil, err
	}
	if !owned {
		return nil, domain.ErrApptNotOwned
	}
	rows, err := s.prescriptions.GetManyByAppointment(ctx, input.AppointmentID)
	if err != nil {
		return nil, err
	}
	return &GetPrescriptionsResponse{Prescriptions: rows}, nil
}

type GetAllPrescriptionsInput struct {
	Limit int `json:"limit"`
}

func (s *service) GetAllPrescriptions(ctx context.Context, input GetAllPrescriptionsInput) (*GetPrescriptionsResponse, error) {
	rows, err := s.prescriptions.GetManyByUser(ctx, domain.GetManyByUserInput{
		UserID: auth.GetCurrentUser(ctx).ID,
		Limit:  input.Limit,
	})
	if err != nil {
		return nil, err
	}
	return &GetPrescriptionsResponse{Prescriptions: rows}, nil
}
