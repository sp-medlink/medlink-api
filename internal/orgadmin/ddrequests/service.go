package ddrequests

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/ddrequests/adapters"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/ddrequests/domain"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/ddrequests"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/ddrstatuses"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type Service interface {
	CreateDoctorDepartment(ctx context.Context, input CreateDoctorDepartmentInput) error
	GetDDRequest(ctx context.Context, input GetDDRequestInput) (*GetDDRequestResponse, error)
	GetManyDDRequests(ctx context.Context, input GetManyDDRequestsInput) (*GetManyDDRequestsResponse, error)
}

type service struct {
	pg                *pgxpool.Pool
	doctorDepartments domain.DoctorDepartmentsRepository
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
		d.departments = adapters.NewDepartmentsRepositoryPg(pg)
		d.ddRequests = adapters.NewDDRequestsRepositoryPg(pg)
		d.ddrStatuses = adapters.NewDDRStatusesRepositoryPg(pg)
	}
}

// swagger:parameters createDDRStatusForOrgAdmin
type createDoctorDepartmentParams struct {
	// in: body
	// required: true
	Body CreateDoctorDepartmentParams
}

// swagger:model
type CreateDoctorDepartmentParams struct {
	StatusID int    `json:"status_id"`
	Comments string `json:"comments"`
}

// swagger:model
type CreateDoctorDepartmentInput struct {
	RequestID string `json:"request_id"`
	StatusID  int    `json:"status_id"`
	Comments  string `json:"comments"`
}

func (s *service) CreateDoctorDepartment(ctx context.Context, input CreateDoctorDepartmentInput) error {
	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.ddrStatuses.Create(ctx, tx, domain.CreateDDRStatusInput{
			RequestID: input.RequestID,
			StatusID:  input.StatusID,
			Comments:  input.Comments,
		}); err != nil {
			return err
		}

		if input.StatusID == 1 {
			req, err := s.ddRequests.GetOne(ctx, tx, domain.GetDDRequestInput{RequestID: input.RequestID})
			if err != nil {
				return err
			}

			_, err = s.doctorDepartments.Create(ctx, tx, domain.CreateDoctorDepartmentInput{
				DoctorID:              req.DoctorID,
				DepartmentID:          req.DepartmentID,
				Position:              req.Position,
				Description:           req.Description,
				ApptDurationInMinutes: req.ApptDurationInMinutes,
			})
			if err != nil {
				return err
			}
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

// swagger:response getDDRequestResponseForOrgAdmin
type getDDRequestResponseWrapper struct {
	// in: body
	Body GetDDRequestResponse
}

// swagger:model GetDDRequestResponseForOrgAdmin
type GetDDRequestResponse struct {
	Request *ddrequests.DDRequest  `json:"request"`
	Status  *ddrstatuses.DDRStatus `json:"status"`
}

func (s *service) GetDDRequest(ctx context.Context, input GetDDRequestInput) (*GetDDRequestResponse, error) {
	req, err := s.ddRequests.GetOne(ctx, nil, domain.GetDDRequestInput{RequestID: input.RequestID})
	if err != nil {
		return nil, err
	}

	status, err := s.ddrStatuses.GetOne(ctx, domain.GetDDRStatusInput{RequestID: input.RequestID})
	if err != nil && !errors.Is(err, ddrstatuses.ErrDDRStatusNotFound) {
		return nil, err
	}

	return &GetDDRequestResponse{Request: req, Status: status}, nil
}

type GetManyDDRequestsInput struct {
	OrganizationID string `json:"organization_id"`
}

// swagger:response getManyDDRequestsResponseForOrgAdmin
type getManyDDRequestsResponseWrapper struct {
	// in: body
	Body GetManyDDRequestsResponse
}

// swagger:model GetManyDDRequestsResponseForOrgAdmin
type GetManyDDRequestsResponse struct {
	Requests []*ddrequests.DDRequest `json:"requests"`
}

func (s *service) GetManyDDRequests(ctx context.Context, input GetManyDDRequestsInput) (*GetManyDDRequestsResponse, error) {
	reqs, err := s.ddRequests.GetMany(ctx, domain.GetManyDDRequestsInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	return &GetManyDDRequestsResponse{Requests: reqs}, nil
}
