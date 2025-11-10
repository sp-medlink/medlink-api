package profile

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getPersonalProfile endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getPersonalProfile: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("profile.getPersonalProfile"))(newEndpointGetPersonalProfile(s)),
	}
}

func newEndpointGetPersonalProfile(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetPersonalProfile(ctx, request.(GetPersonalProfileInput))
	}
}
