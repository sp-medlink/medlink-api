package login

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/login/adapters"
	"github.com/sp-medlink/medlink-api/internal/login/domain"
	"github.com/sp-medlink/medlink-api/pkg/jwthelper"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	SignUp(ctx context.Context, input SignUpInput) (*SignUpResponse, error)
	SignIn(ctx context.Context, input SignInInput) (*SignInResponse, error)
}

type service struct {
	pg           *pgxpool.Pool
	users        domain.UsersRepository
	usersAvatars domain.UsersAvatarsRepository
	usersRoles   domain.UsersRolesRepository
	jwtTokens    domain.AccessTokensRepository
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
		d.users = adapters.NewUsersRepositoryPg(pg)
		d.usersRoles = adapters.NewUsersRolesRepositoryPg(pg)
	}
}

func WithJWTClient(jwt *jwthelper.Client) option {
	return func(d *service) {
		d.jwtTokens = adapters.NewAccessTokensRepositoryJWT(jwt)
	}
}

type SignUpInput struct {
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

type SignUpResponse struct {
	UserID string `json:"user_id"`
}

func (s *service) SignUp(ctx context.Context, input SignUpInput) (*SignUpResponse, error) {
	hashedPwd, err := bcrypt.GenerateFromPassword([]byte(input.Password), 12)
	if err != nil {
		return nil, err
	}

	var userId string

	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		userId, err = s.users.Create(ctx, tx, domain.CreateUserInput{
			FirstName:      input.FirstName,
			LastName:       input.LastName,
			IIN:            input.IIN,
			PhoneNumber:    input.PhoneNumber,
			Email:          input.Email,
			HashedPassword: string(hashedPwd),
			BirthDate:      input.BirthDate,
			Gender:         input.Gender,
			Address:        input.Address,
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				if pgErr.Code == "23505" {
					return domain.ErrUserExists
				}
			}

			return err
		}

		/*
			if err := s.usersAvatars.Create(ctx, tx, domain.CreateUserAvatarInput{
				UserID:     userId,
				AvatarPath: "",
			}); err != nil {
				return err
			}
		*/

		if err := s.usersRoles.Create(ctx, tx, domain.CreateUserRoleInput{
			UserID: userId,
			RoleID: 1,
		}); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return &SignUpResponse{UserID: userId}, nil
}

type SignInInput struct {
	EmailOrPhoneOrIIN string `json:"email_or_phone_or_iin"`
	Password          string `json:"password"`
}

type SignInResponse struct {
	Token     string `json:"token"`
	TokenType string `json:"token_type"`
	ExpiresIn int    `json:"expires_in"`
}

func (s *service) SignIn(ctx context.Context, input SignInInput) (*SignInResponse, error) {
	user, err := s.users.GetOne(ctx, domain.GetUserInput{
		EmailOrPhoneOrIIN: input.EmailOrPhoneOrIIN,
	})
	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return nil, domain.ErrInvalidPassword
	} else if err != nil {
		return nil, err
	}

	token, err := s.jwtTokens.CreateToken(ctx, domain.CreateTokenInput{
		UserID: user.ID,
	})
	if err != nil {
		return nil, err
	}

	return &SignInResponse{
		Token:     token,
		TokenType: "Bearer",
		ExpiresIn: int(domain.JWTTokenTTL.Seconds()),
	}, nil
}
