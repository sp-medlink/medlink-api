package mydocprofile

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	createProfile endpoint.Endpoint
	getProfile    endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		createProfile: kithelper.ChainMiddlewares([]endpoint.Middleware{middlewares[0]}, kithelper.OperationNameMiddleware("doctor.mydocprofile.createProfile"))(newEndpointCreateDoctor(s)),
		getProfile:    kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.mydocprofile.getProfile"))(newEndpointGetDoctor(s)),
	}
}

func newEndpointCreateDoctor(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.CreateProfile(ctx, request.(CreateProfileInput))
	}
}

func newEndpointGetDoctor(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetProfile(ctx)
	}
}
