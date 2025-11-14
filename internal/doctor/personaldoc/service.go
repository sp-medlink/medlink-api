package personaldoc

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/personaldoc/adapters"
	"github.com/sp-medlink/medlink-api/internal/doctor/personaldoc/domain"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type Service interface {
	CreateDoctor(ctx context.Context, input CreateDoctorInput) (*CreateDoctorResponse, error)
	GetDoctor(ctx context.Context) (*GetDoctorResponse, error)
}

type service struct {
	pg         *pgxpool.Pool
	doctors    domain.DoctorsRepository
	usersRoles domain.UsersRolesRepository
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
		d.doctors = adapters.NewDoctorsRepositoryPg(pg)
		d.usersRoles = adapters.NewUsersRolesRepositoryPg(pg)
	}
}

// swagger:parameters createDoctor
type createDoctorParams struct {
	// in: body
	// required: true
	Body CreateDoctorInput
}

// swagger:model
type CreateDoctorInput struct {
	Experience string `json:"experience"`
}

// swagger:response createDoctorResponse
type createDoctorResponseWrapper struct {
	// in: body
	Body CreateDoctorResponse
}

// swagger:model
type CreateDoctorResponse struct {
	DoctorID string `json:"doctor_id"`
}

func (s *service) CreateDoctor(ctx context.Context, input CreateDoctorInput) (*CreateDoctorResponse, error) {
	var docId string

	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		id, err := s.doctors.Create(ctx, tx, domain.CreateDoctorInput{
			UserID:     auth.GetCurrentUser(ctx).ID,
			Experience: input.Experience,
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				if pgErr.Code == "23505" {
					return domain.ErrDocExists
				}
			}

			return err
		}

		docId = id

		userRole, err := s.usersRoles.GetOne(ctx, tx, domain.GetUserRoleInput{
			UserID: auth.GetCurrentUser(ctx).ID,
			RoleID: 4,
		})
		if err != nil && !errors.Is(err, domain.ErrUserRoleNotFound) {
			return err
		}
		if userRole == nil {
			if err := s.usersRoles.Create(ctx, tx, domain.CreateUserRoleInput{
				UserID: auth.GetCurrentUser(ctx).ID,
				RoleID: 4,
			}); err != nil {
				return err
			}
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return &CreateDoctorResponse{DoctorID: docId}, nil
}

// swagger:response getDoctorResponse
type getDoctorResponseWrapper struct {
	// in: body
	Body GetDoctorResponse
}

// swagger:model
type GetDoctorResponse struct {
	Doctor *domain.Doctor `json:"doctor"`
}

func (s *service) GetDoctor(ctx context.Context) (*GetDoctorResponse, error) {
	doc, err := s.doctors.GetOne(ctx, domain.GetDoctorInput{UserID: auth.GetCurrentUser(ctx).ID})
	if err != nil {
		return nil, err
	}

	return &GetDoctorResponse{Doctor: doc}, nil
}
