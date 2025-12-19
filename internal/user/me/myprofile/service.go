package myprofile

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/internal/user/me/myprofile/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/me/myprofile/domain"
)

type Service interface {
	GetProfile(ctx context.Context) (*GetProfileResponse, error)
	UpdateProfile(ctx context.Context, input UpdateProfileInput) error
	DeleteProfile(ctx context.Context) error
}

type service struct {
	users domain.UsersRepository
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
		d.users = adapters.NewUsersRepositoryPg(pg)
	}
}

// swagger:response getProfileResponseForUser
type getProfileResponseWrapper struct {
	// in: body
	Body GetProfileResponse
}

// swagger:model GetProfileResponseForUser
type GetProfileResponse struct {
	User *domain.User `json:"user"`
}

func (s *service) GetProfile(ctx context.Context) (*GetProfileResponse, error) {
	user, err := s.users.GetOne(ctx, domain.GetUserInput{
		UserID: auth.GetCurrentUser(ctx).ID,
	})
	if err != nil {
		return nil, err
	}

	return &GetProfileResponse{
		User: user,
	}, nil
}

// swagger:parameters updateProfile
type updateProfileParams struct {
	// in: body
	// required: true
	Body UpdateProfileInput
}

// swagger:model
type UpdateProfileInput struct {
	AvatarPath  string `json:"avatar_path"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	IIN         string `json:"iin"`
	PhoneNumber string `json:"phone_number"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	BirthDate   string `json:"birth_date"`
	Gender      string `json:"gender"`
	Address     string `json:"address"`
}

func (s *service) UpdateProfile(ctx context.Context, input UpdateProfileInput) error {
	_, err := s.users.GetOne(ctx, domain.GetUserInput{
		UserID: auth.GetCurrentUser(ctx).ID,
	})
	if err != nil {
		return err
	}

	return s.users.Update(ctx, domain.UpdateUserInput{
		UserID:      auth.GetCurrentUser(ctx).ID,
		AvatarPath:  input.AvatarPath,
		FirstName:   input.FirstName,
		LastName:    input.LastName,
		IIN:         input.IIN,
		PhoneNumber: input.PhoneNumber,
		Email:       input.Email,
		BirthDate:   input.BirthDate,
		Gender:      input.Gender,
		Address:     input.Address,
	})
}

func (s *service) DeleteProfile(ctx context.Context) error {
	_, err := s.users.GetOne(ctx, domain.GetUserInput{
		UserID: auth.GetCurrentUser(ctx).ID,
	})
	if err != nil {
		return err
	}

	return s.users.Delete(ctx, domain.DeleteUserInput{UserID: auth.GetCurrentUser(ctx).ID})
}
