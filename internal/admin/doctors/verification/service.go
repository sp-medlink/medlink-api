package verification

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/admin/doctors/verification/adapters"
	"github.com/sp-medlink/medlink-api/internal/admin/doctors/verification/domain"
	"github.com/sp-medlink/medlink-api/internal/doctor/repository/doctors"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
)

type Service interface {
	GetManyVerifications(ctx context.Context, input GetManyVerificationsInput) (*GetManyVerificationsResponse, error)
	GetVerification(ctx context.Context, input GetVerificationInput) (*VerificationInfo, error)
	ApproveVerification(ctx context.Context, input ApproveVerificationInput) error
	RejectVerification(ctx context.Context, input RejectVerificationInput) error
	RevokeVerification(ctx context.Context, input RevokeVerificationInput) error
}

type service struct {
	doctors domain.DoctorsRepository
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
		d.doctors = adapters.NewDoctorsRepositoryPg(pg)
	}
}

// swagger:model VerificationInfoForAdmin
type VerificationInfo struct {
	DoctorID           string  `json:"doctor_id"`
	UserID             string  `json:"user_id"`
	AvatarPath         string  `json:"avatar_path"`
	FirstName          string  `json:"first_name"`
	LastName           string  `json:"last_name"`
	Education          string  `json:"education"`
	Experience         string  `json:"experience"`
	LicenseNumber      string  `json:"license_number"`
	LicenseCountry     string  `json:"license_country"`
	LicenseIssuedAt    *string `json:"license_issued_at"`
	LicenseExpiresAt   *string `json:"license_expires_at"`
	VerificationStatus string  `json:"verification_status"`
	VerifiedBy         *string `json:"verified_by"`
	VerifiedAt         *string `json:"verified_at"`
	RejectionReason    string  `json:"rejection_reason"`
	SubmittedAt        string  `json:"submitted_at"`
}

func toVerificationInfo(d *doctors.Doctor) *VerificationInfo {
	info := &VerificationInfo{
		DoctorID:           d.ID,
		UserID:             d.UserID,
		AvatarPath:         d.AvatarPath,
		FirstName:          d.FirstName,
		LastName:           d.LastName,
		Education:          d.Education,
		Experience:         d.Experience,
		LicenseNumber:      d.LicenseNumber,
		LicenseCountry:     d.LicenseCountry,
		VerificationStatus: d.VerificationStatus,
		VerifiedBy:         d.VerifiedBy,
		RejectionReason:    d.RejectionReason,
		SubmittedAt:        d.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if d.LicenseIssuedAt != nil {
		s := d.LicenseIssuedAt.Format("2006-01-02")
		info.LicenseIssuedAt = &s
	}
	if d.LicenseExpiresAt != nil {
		s := d.LicenseExpiresAt.Format("2006-01-02")
		info.LicenseExpiresAt = &s
	}
	if d.VerifiedAt != nil {
		s := d.VerifiedAt.Format("2006-01-02T15:04:05Z07:00")
		info.VerifiedAt = &s
	}
	return info
}

// swagger:parameters getManyVerificationsForAdmin
type GetManyVerificationsInput struct {
	// Filter by verification status (pending, approved, rejected, revoked).
	// in: query
	VerificationStatus string `json:"verification_status"`
}

// swagger:response getManyVerificationsResponseForAdmin
type getManyVerificationsResponseWrapper struct {
	// in: body
	Body GetManyVerificationsResponse
}

// swagger:model GetManyVerificationsResponseForAdmin
type GetManyVerificationsResponse struct {
	Verifications []*VerificationInfo `json:"verifications"`
}

func (s *service) GetManyVerifications(ctx context.Context, input GetManyVerificationsInput) (*GetManyVerificationsResponse, error) {
	if input.VerificationStatus != "" && !isValidStatus(input.VerificationStatus) {
		return nil, domain.ErrInvalidStatus
	}

	docs, err := s.doctors.GetMany(ctx, domain.GetManyDoctorsInput{
		VerificationStatus: input.VerificationStatus,
	})
	if err != nil {
		return nil, err
	}

	resp := &GetManyVerificationsResponse{
		Verifications: make([]*VerificationInfo, 0, len(docs)),
	}
	for _, d := range docs {
		resp.Verifications = append(resp.Verifications, toVerificationInfo(d))
	}

	return resp, nil
}

type GetVerificationInput struct {
	DoctorID string
}

func (s *service) GetVerification(ctx context.Context, input GetVerificationInput) (*VerificationInfo, error) {
	doc, err := s.doctors.GetOne(ctx, domain.GetDoctorInput{DoctorID: input.DoctorID})
	if err != nil {
		return nil, err
	}

	return toVerificationInfo(doc), nil
}

type ApproveVerificationInput struct {
	DoctorID string
}

func (s *service) ApproveVerification(ctx context.Context, input ApproveVerificationInput) error {
	doc, err := s.doctors.GetOne(ctx, domain.GetDoctorInput{DoctorID: input.DoctorID})
	if err != nil {
		return err
	}
	if doc.VerificationStatus == doctors.VerificationStatusApproved {
		return domain.ErrDocAlreadyApproved
	}

	return s.doctors.UpdateStatus(ctx, domain.UpdateStatusInput{
		DoctorID:           input.DoctorID,
		VerificationStatus: doctors.VerificationStatusApproved,
		VerifiedBy:         auth.GetCurrentUser(ctx).ID,
		RejectionReason:    "",
	})
}

// swagger:model RejectVerificationInputForAdmin
type RejectVerificationInput struct {
	DoctorID string `json:"-"`
	Reason   string `json:"reason"`
}

func (s *service) RejectVerification(ctx context.Context, input RejectVerificationInput) error {
	if input.Reason == "" {
		return domain.ErrRejectionReasonEmpty
	}

	doc, err := s.doctors.GetOne(ctx, domain.GetDoctorInput{DoctorID: input.DoctorID})
	if err != nil {
		return err
	}
	if doc.VerificationStatus != doctors.VerificationStatusPending {
		return domain.ErrDocNotPending
	}

	return s.doctors.UpdateStatus(ctx, domain.UpdateStatusInput{
		DoctorID:           input.DoctorID,
		VerificationStatus: doctors.VerificationStatusRejected,
		VerifiedBy:         auth.GetCurrentUser(ctx).ID,
		RejectionReason:    input.Reason,
	})
}

// swagger:model RevokeVerificationInputForAdmin
type RevokeVerificationInput struct {
	DoctorID string `json:"-"`
	Reason   string `json:"reason"`
}

func (s *service) RevokeVerification(ctx context.Context, input RevokeVerificationInput) error {
	if input.Reason == "" {
		return domain.ErrRejectionReasonEmpty
	}

	doc, err := s.doctors.GetOne(ctx, domain.GetDoctorInput{DoctorID: input.DoctorID})
	if err != nil {
		return err
	}
	if doc.VerificationStatus != doctors.VerificationStatusApproved {
		return domain.ErrDocNotApproved
	}

	return s.doctors.UpdateStatus(ctx, domain.UpdateStatusInput{
		DoctorID:           input.DoctorID,
		VerificationStatus: doctors.VerificationStatusRevoked,
		VerifiedBy:         auth.GetCurrentUser(ctx).ID,
		RejectionReason:    input.Reason,
	})
}

func isValidStatus(status string) bool {
	switch status {
	case doctors.VerificationStatusPending,
		doctors.VerificationStatusApproved,
		doctors.VerificationStatusRejected,
		doctors.VerificationStatusRevoked:
		return true
	}
	return false
}
