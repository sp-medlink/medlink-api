package orgrequests

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/admin/orgrequests/adapters"
	"github.com/sp-medlink/medlink-api/internal/admin/orgrequests/domain"
	"github.com/sp-medlink/medlink-api/internal/admin/repository/orgrequests"
	"github.com/sp-medlink/medlink-api/internal/admin/repository/orstatuses"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type Service interface {
	CreateORStatus(ctx context.Context, input CreateOrganizationInput) error
	GetOrgRequest(ctx context.Context, input GetOrgRequestInput) (*GetOrgRequestResponse, error)
	GetManyOrgRequests(ctx context.Context) (*GetManyOrgRequestsResponse, error)
}

type service struct {
	pg            *pgxpool.Pool
	organizations domain.OrganizationsRepository
	orgsAdmins    domain.OrgsAdminsRepository
	orgRequests   domain.OrgRequestsRepository
	orStatuses    domain.ORStatusesRepository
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
		d.organizations = adapters.NewOrganizationsRepositoryPg(pg)
		d.orgsAdmins = adapters.NewOrgsAdminsRepositoryPg(pg)
		d.orgRequests = adapters.NewOrgRequestsRepositoryPg(pg)
		d.orStatuses = adapters.NewORStatusesRepositoryPg(pg)
	}
}

// swagger:parameters createORStatusForAdmin
type createOrganizationParamsWrapper struct {
	// in: body
	// required: true
	Body CreateOrganizationParams
}

// swagger:model CreateORStatusForAdminParams
type CreateOrganizationParams struct {
	StatusID int    `json:"status_id"`
	Comments string `json:"comments"`
}

type CreateOrganizationInput struct {
	RequestID string `json:"request_id"`
	StatusID  int    `json:"status_id"`
	Comments  string `json:"comments"`
}

func (s *service) CreateORStatus(ctx context.Context, input CreateOrganizationInput) error {
	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.orStatuses.Create(ctx, tx, domain.CreateORStatusInput{
			RequestID: input.RequestID,
			AdminID:   auth.GetCurrentUser(ctx).ID,
			StatusID:  input.StatusID,
			Comments:  input.Comments,
		}); err != nil {
			return err
		}

		if input.StatusID == 1 {
			req, err := s.orgRequests.GetOne(ctx, tx, domain.GetOrgRequestInput{RequestID: input.RequestID})
			if err != nil {
				return err
			}

			organizationId, err := s.organizations.Create(ctx, tx, domain.CreateOrganizationInput{
				AvatarPath:   req.AvatarPath,
				Name:         req.Name,
				UIN:          req.UIN,
				Address:      req.Address,
				PhoneNumber:  req.PhoneNumber,
				LaunchDate:   req.LaunchDate.Format("2006-01-02"),
				WorkingHours: req.WorkingHours,
			})
			if err != nil {
				var pgErr *pgconn.PgError
				if errors.As(err, &pgErr) {
					if pgErr.Code == "23505" {
						return domain.ErrOrgExists
					}
				}

				return err
			}

			if err := s.orgsAdmins.Create(ctx, tx, domain.CreateOrgAdminInput{
				OrganizationID: organizationId,
				AdminID:        auth.GetCurrentUser(ctx).ID,
			}); err != nil {
				return err
			}
		}

		return nil
	}); err != nil {
		return err
	}

	return nil
}

type GetOrgRequestInput struct {
	RequestID string `json:"request_id"`
}

// swagger:response getOrgRequestResponseForAdmin
type getDDRequestResponseWrapper struct {
	// in: body
	Body GetOrgRequestResponse
}

// swagger:model GetDDRequestResponseForAdmin
type GetOrgRequestResponse struct {
	Request *orgrequests.OrgRequest `json:"request"`
	Status  *orstatuses.ORStatus    `json:"status"`
}

func (s *service) GetOrgRequest(ctx context.Context, input GetOrgRequestInput) (*GetOrgRequestResponse, error) {
	req, err := s.orgRequests.GetOne(ctx, nil, domain.GetOrgRequestInput{RequestID: input.RequestID})
	if err != nil {
		return nil, err
	}

	status, err := s.orStatuses.GetOne(ctx, domain.GetORStatusInput{RequestID: input.RequestID})
	if err != nil && !errors.Is(err, orstatuses.ErrORStatusNotFound) {
		return nil, err
	}

	return &GetOrgRequestResponse{Request: req, Status: status}, nil
}

// swagger:response getManyOrgRequestsResponseForAdmin
type getManyDDRequestsResponseWrapper struct {
	// in: body
	Body GetManyOrgRequestsResponse
}

// swagger:model GetManyDDRequestsResponseForAdmin
type GetManyOrgRequestsResponse struct {
	Requests []*orgrequests.OrgRequest `json:"requests"`
}

func (s *service) GetManyOrgRequests(ctx context.Context) (*GetManyOrgRequestsResponse, error) {
	reqs, err := s.orgRequests.GetMany(ctx, domain.GetManyOrgRequestsInput{UserID: auth.GetCurrentUser(ctx).ID})
	if err != nil {
		return nil, err
	}

	return &GetManyOrgRequestsResponse{Requests: reqs}, nil
}
