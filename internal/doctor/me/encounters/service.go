package encounters

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/encounters/adapters"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/encounters/domain"
)

// Appointment statuses under which we accept encounter writes. We
// admit `confirmed` because the UI collapsed the old three-step
// (confirm → start → complete) into two, so there's no longer a
// dedicated in_progress step the doctor walks through before writing.
var writableStatuses = map[string]struct{}{
	"confirmed":   {},
	"in_progress": {},
	"completed":   {},
}

type Service interface {
	WriteEncounter(ctx context.Context, input WriteEncounterInput) error
	GetByAppointment(ctx context.Context, input GetByAppointmentInput) (*GetEncounterResponse, error)
}

type service struct {
	encounters domain.EncountersRepository
	appts      domain.AppointmentsRepository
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
		s.encounters = adapters.NewEncountersRepositoryPg(pg)
		s.appts = adapters.NewApptsRepositoryPg(pg)
	}
}

// ===== Write ====================================================

// swagger:parameters writeEncounter
type writeEncounterParams struct {
	// in: body
	// required: true
	Body WriteEncounterParams
}

// swagger:model
type WriteEncounterParams struct {
	Note      string `json:"note"`
	Diagnosis string `json:"diagnosis"`
	FollowUp  string `json:"follow_up"`
}

type WriteEncounterInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	AppointmentID      string `json:"appointment_id"`
	Note               string `json:"note"`
	Diagnosis          string `json:"diagnosis"`
	FollowUp           string `json:"follow_up"`
}

func (s *service) WriteEncounter(ctx context.Context, input WriteEncounterInput) error {
	appt, err := s.appts.GetBrief(ctx, input.AppointmentID)
	if err != nil {
		return err
	}
	if appt.DoctorDepartmentID != input.DoctorDepartmentID {
		return domain.ErrApptNotFound
	}
	if appt.DoctorID != authdoc.GetCurrentDoctorID(ctx) {
		return domain.ErrApptWrongDoctor
	}
	if _, ok := writableStatuses[appt.Status]; !ok {
		return domain.ErrApptNotOngoing
	}

	return s.encounters.Upsert(ctx, domain.UpsertInput{
		AppointmentID: input.AppointmentID,
		DoctorID:      appt.DoctorID,
		Note:          strings.TrimSpace(input.Note),
		Diagnosis:     strings.TrimSpace(input.Diagnosis),
		FollowUp:      strings.TrimSpace(input.FollowUp),
	})
}

// ===== Read ======================================================

type GetByAppointmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	AppointmentID      string `json:"appointment_id"`
}

// swagger:response getEncounterResponse
type getEncounterResponseWrapper struct {
	// in: body
	Body GetEncounterResponse
}

// swagger:model
type GetEncounterResponse struct {
	Encounter *domain.Encounter `json:"encounter"`
}

func (s *service) GetByAppointment(ctx context.Context, input GetByAppointmentInput) (*GetEncounterResponse, error) {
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
	enc, err := s.encounters.GetByAppointment(ctx, input.AppointmentID)
	if err != nil {
		return nil, err
	}
	return &GetEncounterResponse{Encounter: enc}, nil
}
