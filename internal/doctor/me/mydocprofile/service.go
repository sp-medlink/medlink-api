package mydocprofile

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	adapters2 "github.com/sp-medlink/medlink-api/internal/doctor/me/mydocprofile/adapters"
	domain2 "github.com/sp-medlink/medlink-api/internal/doctor/me/mydocprofile/domain"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type Service interface {
	CreateProfile(ctx context.Context, input CreateProfileInput) error
	GetProfile(ctx context.Context) (*GetProfileResponse, error)
}

type service struct {
	pg         *pgxpool.Pool
	doctors    domain2.DoctorsRepository
	usersRoles domain2.UsersRolesRepository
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
		d.doctors = adapters2.NewDoctorsRepositoryPg(pg)
		d.usersRoles = adapters2.NewUsersRolesRepositoryPg(pg)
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
		if err := s.doctors.Create(ctx, tx, domain2.CreateDoctorInput{
			UserID:     auth.GetCurrentUser(ctx).ID,
			Education:  input.Education,
			Experience: input.Experience,
		}); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				if pgErr.Code == "23505" {
					return domain2.ErrDocExists
				}
			}

			return err
		}

		userRole, err := s.usersRoles.GetOne(ctx, tx, domain2.GetUserRoleInput{
			UserID: auth.GetCurrentUser(ctx).ID,
			RoleID: 4,
		})
		if err != nil && !errors.Is(err, domain2.ErrUserRoleNotFound) {
			return err
		}
		if userRole == nil {
			if err := s.usersRoles.Create(ctx, tx, domain2.CreateUserRoleInput{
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
	Doctor *domain2.Doctor `json:"doctor"`
}

func (s *service) GetProfile(ctx context.Context) (*GetProfileResponse, error) {
	doc, err := s.doctors.GetOne(ctx, domain2.GetDoctorInput{UserID: auth.GetCurrentUser(ctx).ID})
	if err != nil {
		return nil, err
	}

	return &GetProfileResponse{Doctor: doc}, nil
}
