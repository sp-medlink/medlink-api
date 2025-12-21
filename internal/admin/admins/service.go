package admins

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/admin/admins/adapters"
	"github.com/sp-medlink/medlink-api/internal/admin/admins/domain"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
)

type Service interface {
	CreateAdmin(ctx context.Context, input CreateAdminInput) error
	GetManyAdmins(ctx context.Context) (*GetManyAdminsResponse, error)
	DeleteAdmin(ctx context.Context, input DeleteAdminInput) error
}

type service struct {
	userRoles domain.UserRolesRepository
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
		d.userRoles = adapters.NewUserRolesRepositoryPg(pg)
	}
}

// swagger:parameters createAdminForAdmin
type createAdminParamsWrapper struct {
	// in: body
	// required: true
	Body CreateAdminInput
}

// swagger:model
type CreateAdminInput struct {
	UserID string `json:"user_id"`
}

func (s *service) CreateAdmin(ctx context.Context, input CreateAdminInput) error {
	userRole, err := s.userRoles.GetOne(ctx, domain.GetUserRoleInput{
		UserID: input.UserID,
		RoleID: 2,
	})
	if err != nil && !errors.Is(err, domain.ErrUserRoleNotFound) {
		return err
	}
	if userRole != nil {
		return domain.ErrUserRoleExists
	}

	return s.userRoles.Create(ctx, domain.CreateUserRoleInput{
		UserID: input.UserID,
		RoleID: 2,
	})
}

// swagger:response getManyAdminsResponseForAdmin
type getManyAdminsResponseWrapper struct {
	// in: body
	Body GetManyAdminsResponse
}

// swagger:model GetManyAdminsResponseForAdmin
type GetManyAdminsResponse struct {
	Admins []*domain.UserRole `json:"admins"`
}

func (s *service) GetManyAdmins(ctx context.Context) (*GetManyAdminsResponse, error) {
	admins, err := s.userRoles.GetMany(ctx, domain.GetManyUserRolesInput{
		RoleID: 2,
	})
	if err != nil {
		return nil, err
	}

	return &GetManyAdminsResponse{
		Admins: admins,
	}, nil
}

type DeleteAdminInput struct {
	UserID string `json:"user_id"`
}

func (s *service) DeleteAdmin(ctx context.Context, input DeleteAdminInput) error {
	if input.UserID == auth.GetCurrentUser(ctx).ID {
		return herodot.ErrForbidden.WithReason("ADMIN: Attempt to remove own admin role")
	}

	_, err := s.userRoles.GetOne(ctx, domain.GetUserRoleInput{
		UserID: input.UserID,
		RoleID: 2,
	})
	if err != nil {
		return err
	}

	return s.userRoles.Delete(ctx, domain.DeleteUserRoleInput{
		UserID: input.UserID,
		RoleID: 2,
	})
}
