package personaldoc

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	createDoctor endpoint.Endpoint
	getDoctor    endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		createDoctor: kithelper.ChainMiddlewares([]endpoint.Middleware{middlewares[0]}, kithelper.OperationNameMiddleware("personaldoc.createDoctor"))(newEndpointCreateDoctor(s)),
		getDoctor:    kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("personaldoc.getDoctor"))(newEndpointGetDoctor(s)),
	}
}

func newEndpointCreateDoctor(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.CreateDoctor(ctx, request.(CreateDoctorInput))
	}
}

func newEndpointGetDoctor(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetDoctor(ctx)
	}
}
