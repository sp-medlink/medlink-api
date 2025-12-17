package docmgmt

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getDoctor      endpoint.Endpoint
	getManyDoctors endpoint.Endpoint
	removeDoctor   endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getDoctor:      kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.docmgmt.getDoctor"))(newEndpointGetDoctor(s)),
		getManyDoctors: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.docmgmt.getManyDoctors"))(newEndpointGetManyDoctors(s)),
		removeDoctor:   kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.docmgmt.removeDoctor"))(newEndpointRemoveDoctor(s)),
	}
}

func newEndpointGetDoctor(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetDoctor(ctx, request.(GetDoctorInput))
	}
}

func newEndpointGetManyDoctors(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyDoctors(ctx, request.(GetManyDoctorsInput))
	}
}

func newEndpointRemoveDoctor(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.RemoveDoctor(ctx, request.(RemoveDoctorInput))
	}
}
