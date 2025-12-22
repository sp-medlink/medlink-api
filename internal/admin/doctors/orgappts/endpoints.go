package orgappts

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getAppointment      endpoint.Endpoint
	getManyAppointments endpoint.Endpoint
	deleteAppointment   endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getAppointment:      kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("admin.doctors.orgappts.getAppointment"))(newEndpointGetAppointment(s)),
		getManyAppointments: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("admin.doctors.orgappts.getManyAppointments"))(newEndpointGetManyAppointments(s)),
	}
}

func newEndpointGetAppointment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetAppointment(ctx, request.(GetAppointmentInput))
	}
}

func newEndpointGetManyAppointments(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyAppointments(ctx, request.(GetManyAppointmentsInput))
	}
}

func newEndpointDeleteAppointment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.DeleteAppointment(ctx, request.(DeleteAppointmentInput))
	}
}
