package appointments

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getManyAppointments endpoint.Endpoint
	getAppointment      endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getManyAppointments: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("appointments.getManyAppointments"))(newEndpointGetManyAppointments(s)),
		getAppointment:      kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("appointments.getAppointment"))(newEndpointGetAppointment(s)),
	}
}

func newEndpointGetManyAppointments(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyAppointments(ctx, request.(GetManyAppointmentsInput))
	}
}

func newEndpointGetAppointment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetAppointment(ctx, request.(GetAppointmentInput))
	}
}
