package prescriptions

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/prescriptions/adapters"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/prescriptions/domain"
)

// Same gate as encounters. `confirmed` is admitted so doctors can
// prescribe during the visit without first clicking a separate
// "Start visit" step (the old three-step flow was collapsed to two).
var writableStatuses = map[string]struct{}{
	"confirmed":   {},
	"in_progress": {},
	"completed":   {},
}

type Service interface {
	CreatePrescription(ctx context.Context, input CreateInput) (*CreateResponse, error)
	GetManyByAppointment(ctx context.Context, input GetByApptInput) (*GetManyResponse, error)
	DeletePrescription(ctx context.Context, input DeleteInput) error
}

type service struct {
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
		s.prescriptions = adapters.NewPrescriptionsRepositoryPg(pg)
		s.appts = adapters.NewApptsRepositoryPg(pg)
	}
}

// ===== Create =======================================================

// swagger:parameters createPrescription
type createPrescriptionParams struct {
	// in: body
	// required: true
	Body CreateParams
}

// swagger:model
type CreateParams struct {
	DrugName     string `json:"drug_name"`
	Dose         string `json:"dose"`
	Frequency    string `json:"frequency"`
	DurationDays *int   `json:"duration_days"`
	Notes        string `json:"notes"`
}

type CreateInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	AppointmentID      string `json:"appointment_id"`
	DrugName           string `json:"drug_name"`
	Dose               string `json:"dose"`
	Frequency          string `json:"frequency"`
	DurationDays       *int   `json:"duration_days"`
	Notes              string `json:"notes"`
}

// swagger:response createPrescriptionResponse
type createResponseWrapper struct {
	// in: body
	Body CreateResponse
}

// swagger:model
type CreateResponse struct {
	PrescriptionID string `json:"prescription_id"`
}

func (s *service) CreatePrescription(ctx context.Context, input CreateInput) (*CreateResponse, error) {
	drug := strings.TrimSpace(input.DrugName)
	if drug == "" {
		return nil, domain.ErrDrugNameMissing
	}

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
	if _, ok := writableStatuses[appt.Status]; !ok {
		return nil, domain.ErrApptNotOngoing
	}

	id, err := s.prescriptions.Create(ctx, domain.CreateInput{
		AppointmentID: input.AppointmentID,
		DoctorID:      appt.DoctorID,
		DrugName:      drug,
		Dose:          strings.TrimSpace(input.Dose),
		Frequency:     strings.TrimSpace(input.Frequency),
		DurationDays:  input.DurationDays,
		Notes:         strings.TrimSpace(input.Notes),
	})
	if err != nil {
		return nil, err
	}
	return &CreateResponse{PrescriptionID: id}, nil
}

// ===== List by appointment =========================================

type GetByApptInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	AppointmentID      string `json:"appointment_id"`
}

// swagger:response getManyPrescriptionsResponse
type getManyResponseWrapper struct {
	// in: body
	Body GetManyResponse
}

// swagger:model
type GetManyResponse struct {
	Prescriptions []*domain.Prescription `json:"prescriptions"`
}

func (s *service) GetManyByAppointment(ctx context.Context, input GetByApptInput) (*GetManyResponse, error) {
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
	rows, err := s.prescriptions.GetManyByAppointment(ctx, input.AppointmentID)
	if err != nil {
		return nil, err
	}
	return &GetManyResponse{Prescriptions: rows}, nil
}

// ===== Delete ======================================================

type DeleteInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	AppointmentID      string `json:"appointment_id"`
	PrescriptionID     string `json:"prescription_id"`
}

func (s *service) DeletePrescription(ctx context.Context, input DeleteInput) error {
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
	return s.prescriptions.Delete(ctx, input.PrescriptionID)
}
