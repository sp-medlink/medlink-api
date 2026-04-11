package apptmgmt

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getAppointment       endpoint.Endpoint
	getManyAppointments  endpoint.Endpoint
	setAppointmentStatus endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getAppointment:       kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.apptmgmt.getAppointment"))(newEndpointGetAppointment(s)),
		getManyAppointments:  kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.apptmgmt.getManyAppointments"))(newEndpointGetManyAppointments(s)),
		setAppointmentStatus: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.apptmgmt.setAppointmentStatus"))(newEndpointSetAppointmentStatus(s)),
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

func newEndpointSetAppointmentStatus(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.SetAppointmentActiveStatus(ctx, request.(SetAppointmentActiveStatusInput))
	}
}
