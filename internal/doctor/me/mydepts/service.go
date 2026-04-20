package mydepts

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/mydepts/adapters"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/mydepts/domain"
	"github.com/sp-medlink/medlink-api/internal/doctor/repository/ddrequests"
	"github.com/sp-medlink/medlink-api/internal/doctor/repository/ddrstatuses"
	"github.com/sp-medlink/medlink-api/internal/doctor/repository/docdepts"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type Service interface {
	CreateDoctorDepartment(ctx context.Context, input CreateDoctorDepartmentInput) (*CreateDoctorDepartmentResponse, error)
	GetDoctorDepartment(ctx context.Context, input GetDoctorDepartmentInput) (*GetDoctorDepartmentResponse, error)
	GetManyDoctorDepartments(ctx context.Context) (*GetManyDoctorDepartmentsResponse, error)
	UpdateDoctorDepartment(ctx context.Context, input UpdateDoctorDepartmentInput) error
	DeleteDoctorDepartment(ctx context.Context, input DeleteDoctorDepartmentInput) error
	SetDoctorDepartmentActiveStatus(ctx context.Context, input SetDoctorDepartmentActiveStatusInput) error
	GetDDRequest(ctx context.Context, input GetDDRequestInput) (*GetDDRequestResponse, error)
	GetManyDDRequests(ctx context.Context) (*GetManyDDRequestsResponse, error)
}

type service struct {
	pg                *pgxpool.Pool
	doctorDepartments domain.DoctorDepartmentsRepository
	schedule          domain.ScheduleRepository
	appointments      domain.AppointmentsRepository
	departments       domain.DepartmentsRepository
	ddRequests        domain.DDRequestsRepository
	ddrStatuses       domain.DDRStatusesRepository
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
	return func(d *service) {
		d.pg = pg
		d.doctorDepartments = adapters.NewDoctorDepartmentsRepositoryPg(pg)
		d.schedule = adapters.NewScheduleRepositoryPg(pg)
		d.appointments = adapters.NewAppointmentsRepositoryPg(pg)
		d.departments = adapters.NewDepartmentsRepositoryPg(pg)
		d.ddRequests = adapters.NewDDRequestsRepositoryPg(pg)
		d.ddrStatuses = adapters.NewDDRStatusesRepositoryPg(pg)
	}
}

type getDoctorDepartmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) getDoctorDepartment(ctx context.Context, input getDoctorDepartmentInput) (*docdepts.DoctorDepartment, error) {
	docDep, err := s.doctorDepartments.GetOne(ctx, domain.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if docDep.DoctorID != authdoc.GetCurrentDoctorID(ctx) {
		return nil, docdepts.ErrDocDepNotFound
	}

	return docDep, nil
}

// swagger:parameters createDDRequest
type createDoctorDepartmentParams struct {
	// in: body
	// required: true
	Body CreateDoctorDepartmentInput
}

// swagger:model
type CreateDoctorDepartmentInput struct {
	DepartmentID          string `json:"department_id"`
	Position              string `json:"position"`
	Description           string `json:"description"`
	ApptDurationInMinutes int    `json:"appt_duration_in_minutes"`
}

// swagger:response createDoctorDepartmentResponse
type createDoctorDepartmentResponseWrapper struct {
	// in: body
	Body CreateDoctorDepartmentResponse
}

// swagger:model
type CreateDoctorDepartmentResponse struct {
	RequestID string `json:"request_id"`
}

func (s *service) CreateDoctorDepartment(ctx context.Context, input CreateDoctorDepartmentInput) (*CreateDoctorDepartmentResponse, error) {
	dep, err := s.departments.GetOne(ctx, domain.GetDepartmentInput{DepartmentID: input.DepartmentID})
	if err != nil {
		return nil, err
	}

	if !dep.IsEnabled || !dep.IsActive {
		return nil, domain.ErrDepNotFound
	}

	/*
		docDep, err := s.doctorDepartments.GetOne(ctx, domain.GetDoctorDepartmentInput{
			DoctorID:     authdoc.GetCurrentDoctorID(ctx),
			DepartmentID: input.DepartmentID,
		})
		if err != nil && !errors.Is(err, docdepts.ErrDocDepNotFound) {
			return nil, err
		}
		if docDep != nil {
			return nil, domain.ErrDocDepExists
		}
	*/

	reqId, err := s.ddRequests.Create(ctx, nil, domain.CreateDDRequestInput{
		DoctorID:              authdoc.GetCurrentDoctorID(ctx),
		DepartmentID:          input.DepartmentID,
		Position:              input.Position,
		Description:           input.Description,
		ApptDurationInMinutes: input.ApptDurationInMinutes,
	})
	if err != nil {
		return nil, err
	}

	/*
		docDeptId, err := s.doctorDepartments.Create(ctx, nil, domain.CreateDoctorDepartmentInput{
			DoctorID:              authdoc.GetCurrentDoctorID(ctx),
			DepartmentID:          input.DepartmentID,
			Position:              input.Position,
			Description:           input.Description,
			ApptDurationInMinutes: input.ApptDurationInMinutes,
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				if pgErr.Code == "23505" {
					return nil, domain.ErrDocDepExists
				}
			}

			return nil, err
		}
	*/

	return &CreateDoctorDepartmentResponse{RequestID: reqId}, nil
}

type GetDoctorDepartmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

// swagger:response getDoctorDepartmentResponseForDoctor
type getDoctorDepartmentResponseWrapper struct {
	// in: body
	Body GetDoctorDepartmentResponse
}

// swagger:model GetDoctorDepartmentResponseForDoctor
type GetDoctorDepartmentResponse struct {
	DoctorDepartment *docdepts.DoctorDepartment `json:"doctor_department"`
}

func (s *service) GetDoctorDepartment(ctx context.Context, input GetDoctorDepartmentInput) (*GetDoctorDepartmentResponse, error) {
	docDep, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	return &GetDoctorDepartmentResponse{DoctorDepartment: docDep}, nil
}

// swagger:response getManyDoctorDepartmentsResponseForDoctor
type getManyDoctorDepartmentsResponseWrapper struct {
	// in: body
	Body GetManyDoctorDepartmentsResponse
}

// swagger:model GetManyDoctorDepartmentsResponseForDoctor
type GetManyDoctorDepartmentsResponse struct {
	DoctorsDepartments []*docdepts.DoctorDepartment `json:"doctors_departments"`
}

func (s *service) GetManyDoctorDepartments(ctx context.Context) (*GetManyDoctorDepartmentsResponse, error) {
	docsDeps, err := s.doctorDepartments.GetMany(ctx, domain.GetManyDoctorsDepartmentsInput{
		DoctorID: authdoc.GetCurrentDoctorID(ctx),
	})
	if err != nil {
		return nil, err
	}

	return &GetManyDoctorDepartmentsResponse{DoctorsDepartments: docsDeps}, nil
}

// swagger:parameters updateDoctorDepartment
type updateDoctorDepartmentParamsWrapper struct {
	// in: body
	// required: true
	Body UpdateDoctorDepartmentParams
}

// swagger:model
type UpdateDoctorDepartmentParams struct {
	Position              string `json:"position"`
	Description           string `json:"description"`
	ApptDurationInMinutes int    `json:"appt_duration_in_minutes"`
}

type UpdateDoctorDepartmentInput struct {
	DoctorDepartmentID    string `json:"doctor_department_id"`
	Position              string `json:"position"`
	Description           string `json:"description"`
	ApptDurationInMinutes int    `json:"appt_duration_in_minutes"`
}

func (s *service) UpdateDoctorDepartment(ctx context.Context, input UpdateDoctorDepartmentInput) error {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return err
	}

	return s.doctorDepartments.Update(ctx, domain.UpdateDoctorDepartmentInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		Position:           input.Position,
		Description:        input.Description,
	})
}

type DeleteDoctorDepartmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) DeleteDoctorDepartment(ctx context.Context, input DeleteDoctorDepartmentInput) error {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return err
	}

	return s.doctorDepartments.Delete(ctx, domain.DeleteDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
}

// swagger:parameters setDoctorDepartmentActiveStatus
type setDoctorDepartmentActiveStatusParamsWrapper struct {
	// in: body
	// required: true
	Body SetDoctorDepartmentActiveStatusParams
}

// swagger:model
type SetDoctorDepartmentActiveStatusParams struct {
	IsActive bool `json:"is_active"`
}

type SetDoctorDepartmentActiveStatusInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	IsActive           bool   `json:"is_active"`
}

func (s *service) SetDoctorDepartmentActiveStatus(ctx context.Context, input SetDoctorDepartmentActiveStatusInput) error {
	docDep, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return err
	}

	if !docDep.IsEnabled {
		return domain.ErrDocDeptParentsInactive
	}

	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.doctorDepartments.SetActiveStatus(ctx, tx, domain.SetDoctorDepartmentActiveStatusInput{
			DoctorDepartmentID: input.DoctorDepartmentID,
			IsActive:           input.IsActive,
		}); err != nil {
			return err
		}

		if err := s.schedule.SetEnabledStatus(ctx, tx, domain.SetScheduleEnabledStatusInput{
			DoctorDepartmentID: input.DoctorDepartmentID,
			IsEnabled:          input.IsActive,
		}); err != nil {
			return err
		}

		if err := s.appointments.SetEnabledStatus(ctx, tx, domain.SetAppointmentEnabledStatusInput{
			DoctorDepartmentID: input.DoctorDepartmentID,
			IsEnabled:          input.IsActive,
			FromDateAndTime:    time.Now(),
		}); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return err
	}

	return nil
}

type GetDDRequestInput struct {
	RequestID string `json:"request_id"`
}

// swagger:response getDDRequestResponseForDoctor
type getDDRequestResponseWrapper struct {
	// in: body
	Body GetDDRequestResponse
}

// swagger:model GetDDRequestResponseForDoctor
type GetDDRequestResponse struct {
	Request *ddrequests.DDRequest  `json:"request"`
	Status  *ddrstatuses.DDRStatus `json:"status"`
}

func (s *service) GetDDRequest(ctx context.Context, input GetDDRequestInput) (*GetDDRequestResponse, error) {
	req, err := s.ddRequests.GetOne(ctx, domain.GetDDRequestInput{RequestID: input.RequestID})
	if err != nil {
		return nil, err
	}

	status, err := s.ddrStatuses.GetOne(ctx, domain.GetDDRStatusInput{RequestID: input.RequestID})
	if err != nil && !errors.Is(err, ddrstatuses.ErrDDRStatusNotFound) {
		return nil, err
	}

	return &GetDDRequestResponse{Request: req, Status: status}, nil
}

// swagger:response getManyDDRequestsResponseForDoctor
type getManyDDRequestsResponseWrapper struct {
	// in: body
	Body GetManyDDRequestsResponse
}

// swagger:model GetManyDDRequestsResponseForDoctor
type GetManyDDRequestsResponse struct {
	Requests []*ddrequests.DDRequest `json:"requests"`
}

func (s *service) GetManyDDRequests(ctx context.Context) (*GetManyDDRequestsResponse, error) {
	reqs, err := s.ddRequests.GetMany(ctx, domain.GetManyDDRequestsInput{DoctorID: authdoc.GetCurrentDoctorID(ctx)})
	if err != nil {
		return nil, err
	}

	return &GetManyDDRequestsResponse{Requests: reqs}, nil
}
