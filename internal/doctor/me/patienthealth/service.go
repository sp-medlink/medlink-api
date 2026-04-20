package patienthealth

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/patienthealth/adapters"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/patienthealth/domain"
)

type Service interface {
	GetByAppointment(ctx context.Context, input GetByAppointmentInput) (*GetPatientHealthResponse, error)
}

type service struct {
	appts    domain.AppointmentsRepository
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
		s.appts = adapters.NewApptsRepositoryPg(pg)
		s.profiles = adapters.NewProfilesRepositoryPg(pg)
	}
}

type GetByAppointmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	AppointmentID      string `json:"appointment_id"`
}

// swagger:response getPatientHealthResponse
type getPatientHealthResponseWrapper struct {
	// in: body
	Body GetPatientHealthResponse
}

// swagger:model
type GetPatientHealthResponse struct {
	// `null` if the patient has never saved a health profile.
	Profile *domain.Profile `json:"profile"`
}

// GetByAppointment enforces that:
//   - the appointment exists
//   - the appointment belongs to this department
//   - the current doctor owns this department
//
// Only then is the patient's health profile exposed. Missing profile
// is returned as `null` rather than 404 — the common case for a
// patient who never opened the health page.
func (s *service) GetByAppointment(ctx context.Context, input GetByAppointmentInput) (*GetPatientHealthResponse, error) {
	appt, err := s.appts.GetBrief(ctx, input.AppointmentID)
	if err != nil {
		return nil, err
	}
	if appt.DoctorDepartmentID != input.DoctorDepartmentID {
		return nil, domain.ErrApptNotFound
	}
	if appt.DoctorID != authdoc.GetCurrentDoctorID(ctx) {
		return nil, domain.ErrApptWrongDoctor
	}
	profile, err := s.profiles.GetByUserID(ctx, appt.UserID)
	if err != nil {
		if errors.Is(err, domain.ErrProfileNotFound) {
			return &GetPatientHealthResponse{Profile: nil}, nil
		}
		return nil, err
	}
	return &GetPatientHealthResponse{Profile: profile}, nil
}
