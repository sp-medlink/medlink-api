package personaldoc

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	adapters2 "github.com/sp-medlink/medlink-api/internal/doctor/personaldoc/adapters"
	domain2 "github.com/sp-medlink/medlink-api/internal/doctor/personaldoc/domain"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type Service interface {
	CreateDoctor(ctx context.Context, input CreateDoctorInput) (*CreateDoctorResponse, error)
	GetDoctor(ctx context.Context) (*GetDoctorResponse, error)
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

type CreateDoctorInput struct {
	Experience string `json:"experience"`
}

type CreateDoctorResponse struct {
	DoctorID string `json:"doctor_id"`
}

func (s *service) CreateDoctor(ctx context.Context, input CreateDoctorInput) (*CreateDoctorResponse, error) {
	var docId string

	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		id, err := s.doctors.Create(ctx, tx, domain2.CreateDoctorInput{
			UserID:     auth.GetCurrentUser(ctx).ID,
			Experience: input.Experience,
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				if pgErr.Code == "23505" {
					return domain2.ErrDocExists
				}
			}

			return err
		}

		docId = id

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
		return nil, err
	}

	return &CreateDoctorResponse{DoctorID: docId}, nil
}

type GetDoctorResponse struct {
	Doctor *domain2.Doctor `json:"doctor"`
}

func (s *service) GetDoctor(ctx context.Context) (*GetDoctorResponse, error) {
	doc, err := s.doctors.GetOne(ctx, domain2.GetDoctorInput{UserID: auth.GetCurrentUser(ctx).ID})
	if err != nil {
		return nil, err
	}

	return &GetDoctorResponse{Doctor: doc}, nil
}
