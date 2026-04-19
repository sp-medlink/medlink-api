package dynamic

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-kit/kit/endpoint"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/doctor/repository/doctors"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
)

func AuthDoctorMiddleware(s authdoc.Service, allowRequest bool) endpoint.Middleware {
	return func(next endpoint.Endpoint) endpoint.Endpoint {
		return func(ctx context.Context, request interface{}) (response interface{}, err error) {
			resp, err := s.AuthenticateDoctorRequest(ctx)
			if err != nil {
				if errors.Is(err, doctors.ErrDocNotFound) {
					if allowRequest {
						return next(ctx, request)
					}

					return nil, herodot.ErrForbidden.WithReason(fmt.Sprintf("Required role(s): doctor, received role(s): %s", auth.GetCurrentUser(ctx).Roles))
				}
				return nil, err
			}

			if !allowRequest && resp.VerificationStatus != doctors.VerificationStatusApproved {
				return nil, herodot.ErrForbidden.WithReason(fmt.Sprintf("Doctor not verified: %s", resp.VerificationStatus))
			}

			newCtx := context.WithValue(ctx, authdoc.ContextKeyDoctorID, resp.DoctorID)
			return next(newCtx, request)
		}
	}
}
