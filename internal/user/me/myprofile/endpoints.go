package myprofile

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getProfile    endpoint.Endpoint
	updateProfile endpoint.Endpoint
	deleteProfile endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getProfile:    kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.myprofile.getProfile"))(newEndpointGetProfile(s)),
		updateProfile: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.myprofile.updateProfile"))(newEndpointUpdateProfile(s)),
		deleteProfile: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.myprofile.deleteProfile"))(newEndpointDeleteProfile(s)),
	}
}

func newEndpointGetProfile(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetProfile(ctx)
	}
}

func newEndpointUpdateProfile(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.UpdateProfile(ctx, request.(UpdateProfileInput))
	}
}

func newEndpointDeleteProfile(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.DeleteProfile(ctx)
	}
}
