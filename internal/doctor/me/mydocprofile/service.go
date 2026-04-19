package mydocprofile

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/mydocprofile/adapters"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/mydocprofile/domain"
	"github.com/sp-medlink/medlink-api/internal/doctor/repository/doctors"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type Service interface {
	CreateProfile(ctx context.Context, input CreateProfileInput) error
	GetProfile(ctx context.Context) (*GetProfileResponse, error)
	UpdateProfile(ctx context.Context, input UpdateProfileInput) error
	DeleteProfile(ctx context.Context) error
}

type service struct {
	pg        *pgxpool.Pool
	doctors   domain.DoctorsRepository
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
		d.pg = pg
		d.doctors = adapters.NewDoctorsRepositoryPg(pg)
		d.userRoles = adapters.NewUserRolesRepositoryPg(pg)
	}
}

// swagger:parameters createProfileForDoctor
type createProfileParams struct {
	// in: body
	// required: true
	Body CreateProfileInput
}

// swagger:model CreateProfileInputForDoctor
type CreateProfileInput struct {
	Education        string `json:"education"`
	Experience       string `json:"experience"`
	LicenseNumber    string `json:"license_number"`
	LicenseCountry   string `json:"license_country"`
	LicenseIssuedAt  string `json:"license_issued_at"`
	LicenseExpiresAt string `json:"license_expires_at"`
}

func (s *service) CreateProfile(ctx context.Context, input CreateProfileInput) error {
	if input.LicenseNumber == "" {
		return domain.ErrLicenseNumberMissing
	}
	if input.LicenseCountry == "" {
		return domain.ErrLicenseCountryMissing
	}

	userID := auth.GetCurrentUser(ctx).ID

	doc, err := s.doctors.GetOne(ctx, domain.GetDoctorInput{UserID: userID})
	if err != nil && !errors.Is(err, domain.ErrUserRoleNotFound) {
		return err
	}

	// Resubmission path: a prior submission was rejected or the doctor
	// was revoked. Overwrite the existing row in place and reset
	// verification state to pending — the `doctor` role stays on the
	// user_roles table across this transition, so we don't touch it.
	if doc != nil {
		if doc.VerificationStatus != doctors.VerificationStatusRejected &&
			doc.VerificationStatus != doctors.VerificationStatusRevoked {
			return domain.ErrDocExists
		}

		return s.doctors.Resubmit(ctx, domain.ResubmitDoctorInput{
			UserID:           userID,
			Education:        input.Education,
			Experience:       input.Experience,
			LicenseNumber:    input.LicenseNumber,
			LicenseCountry:   input.LicenseCountry,
			LicenseIssuedAt:  input.LicenseIssuedAt,
			LicenseExpiresAt: input.LicenseExpiresAt,
		})
	}

	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.doctors.Create(ctx, tx, domain.CreateDoctorInput{
			UserID:           userID,
			Education:        input.Education,
			Experience:       input.Experience,
			LicenseNumber:    input.LicenseNumber,
			LicenseCountry:   input.LicenseCountry,
			LicenseIssuedAt:  input.LicenseIssuedAt,
			LicenseExpiresAt: input.LicenseExpiresAt,
		}); err != nil {
			return err
		}

		if err := s.userRoles.Create(ctx, tx, domain.CreateUserRoleInput{
			UserID: userID,
			RoleID: 3,
		}); err != nil {
			return err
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
	Doctor *doctors.Doctor `json:"doctor"`
}

func (s *service) GetProfile(ctx context.Context) (*GetProfileResponse, error) {
	doc, err := s.doctors.GetOne(ctx, domain.GetDoctorInput{UserID: auth.GetCurrentUser(ctx).ID})
	if err != nil {
		return nil, err
	}

	return &GetProfileResponse{Doctor: doc}, nil
}

// swagger:parameters updateProfileForDoctor
type updateProfileParams struct {
	// in: body
	// required: true
	Body UpdateProfileInput
}

// swagger:model UpdateProfileInputForDoctor
type UpdateProfileInput struct {
	Education  string `json:"education"`
	Experience string `json:"experience"`
}

func (s *service) UpdateProfile(ctx context.Context, input UpdateProfileInput) error {
	_, err := s.doctors.GetOne(ctx, domain.GetDoctorInput{UserID: auth.GetCurrentUser(ctx).ID})
	if err != nil {
		return err
	}

	return s.doctors.Update(ctx, domain.UpdateDoctorInput{
		UserID:     auth.GetCurrentUser(ctx).ID,
		Education:  input.Education,
		Experience: input.Experience,
	})
}

func (s *service) DeleteProfile(ctx context.Context) error {
	_, err := s.doctors.GetOne(ctx, domain.GetDoctorInput{UserID: auth.GetCurrentUser(ctx).ID})
	if err != nil {
		return err
	}

	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.doctors.Delete(ctx, tx, domain.DeleteDoctorInput{UserID: auth.GetCurrentUser(ctx).ID}); err != nil {
			return err
		}

		if err := s.userRoles.Delete(ctx, tx, domain.DeleteUserRoleInput{
			UserID: auth.GetCurrentUser(ctx).ID,
			RoleID: 3,
		}); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return err
	}

	return nil
}
