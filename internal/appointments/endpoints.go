package appointments

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	createAppointment endpoint.Endpoint
	updateAppointment endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		createAppointment: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("appointments.createAppointment"))(newEndpointCreateAppointment(s)),
		updateAppointment: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("appointments.updateAppointment"))(newEndpointUpdateAppointment(s)),
	}
}

func newEndpointCreateAppointment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.CreateAppointment(ctx, request.(CreateAppointmentInput))
	}
}

func newEndpointUpdateAppointment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.UpdateAppointment(ctx, request.(UpdateAppointmentInput))
	}
}
