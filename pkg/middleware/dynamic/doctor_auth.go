package dynamic

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
)

func DoctorAuthMiddleware(s authdoc.Service) endpoint.Middleware {
	return func(next endpoint.Endpoint) endpoint.Endpoint {
		return func(ctx context.Context, request interface{}) (response interface{}, err error) {
			resp, err := s.AuthenticateDoctorRequest(ctx)
			if err != nil {
				return nil, err
			}

			newCtx := context.WithValue(ctx, authdoc.ContextKeyDoctorID, resp.DoctorID)
			return next(newCtx, request)
		}
	}
}
