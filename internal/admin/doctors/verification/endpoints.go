package verification

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getManyVerifications endpoint.Endpoint
	getVerification      endpoint.Endpoint
	approveVerification  endpoint.Endpoint
	rejectVerification   endpoint.Endpoint
	revokeVerification   endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getManyVerifications: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("admin.doctors.verification.getManyVerifications"))(newEndpointGetManyVerifications(s)),
		getVerification:      kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("admin.doctors.verification.getVerification"))(newEndpointGetVerification(s)),
		approveVerification:  kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("admin.doctors.verification.approveVerification"))(newEndpointApproveVerification(s)),
		rejectVerification:   kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("admin.doctors.verification.rejectVerification"))(newEndpointRejectVerification(s)),
		revokeVerification:   kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("admin.doctors.verification.revokeVerification"))(newEndpointRevokeVerification(s)),
	}
}

func newEndpointGetManyVerifications(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyVerifications(ctx, request.(GetManyVerificationsInput))
	}
}

func newEndpointGetVerification(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetVerification(ctx, request.(GetVerificationInput))
	}
}

func newEndpointApproveVerification(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.ApproveVerification(ctx, request.(ApproveVerificationInput))
	}
}

func newEndpointRejectVerification(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.RejectVerification(ctx, request.(RejectVerificationInput))
	}
}

func newEndpointRevokeVerification(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.RevokeVerification(ctx, request.(RevokeVerificationInput))
	}
}
