package apptmgmt

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getAppointment                 endpoint.Endpoint
	getManyAppointments            endpoint.Endpoint
	setAppointmentOnScheduleStatus endpoint.Endpoint
	getVCToken                     endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getAppointment:                 kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.apptmgmt.getAppointment"))(newEndpointGetAppointment(s)),
		getManyAppointments:            kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.apptmgmt.getManyAppointments"))(newEndpointGetManyAppointments(s)),
		setAppointmentOnScheduleStatus: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.apptmgmt.setAppointmentOnScheduleStatus"))(newEndpointSetAppointmentOnScheduleStatus(s)),
		getVCToken:                     kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.apptmgmt.getVCToken"))(newEndpointGetVCToken(s)),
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

func newEndpointSetAppointmentOnScheduleStatus(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.SetAppointmentOnScheduleStatus(ctx, request.(SetAppointmentOnScheduleStatusInput))
	}
}

func newEndpointGetVCToken(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetVCToken(ctx, request.(GetVCTokenInput))
	}
}
