package mydocprofile

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/mydocprofile/adapters"
	"github.com/sp-medlink/medlink-api/internal/doctor/mydocprofile/domain"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type Service interface {
	CreateProfile(ctx context.Context, input CreateProfileInput) error
	GetProfile(ctx context.Context) (*GetProfileResponse, error)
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

// swagger:parameters createProfile
type createProfileParams struct {
	// in: body
	// required: true
	Body CreateProfileInput
}

// swagger:model
type CreateProfileInput struct {
	Education  string `json:"education"`
	Experience string `json:"experience"`
}

func (s *service) CreateProfile(ctx context.Context, input CreateProfileInput) error {
	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.doctors.Create(ctx, tx, domain.CreateDoctorInput{
			UserID:     auth.GetCurrentUser(ctx).ID,
			Education:  input.Education,
			Experience: input.Experience,
		}); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				if pgErr.Code == "23505" {
					return domain.ErrDocExists
				}
			}

			return err
		}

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
		return err
	}

	return nil
}

// swagger:response getProfileResponseForDoctor
type getProfileResponseWrapper struct {
	// in: body
	Body GetProfileResponse
}

// swagger:model GetProfileResponseForDoctor
type GetProfileResponse struct {
	Doctor *domain.Doctor `json:"doctor"`
}

func (s *service) GetProfile(ctx context.Context) (*GetProfileResponse, error) {
	doc, err := s.doctors.GetOne(ctx, domain.GetDoctorInput{UserID: auth.GetCurrentUser(ctx).ID})
	if err != nil {
		return nil, err
	}

	return &GetProfileResponse{Doctor: doc}, nil
}
