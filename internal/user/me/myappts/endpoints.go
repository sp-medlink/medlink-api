package myappts

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	createAppointment      endpoint.Endpoint
	getAppointment         endpoint.Endpoint
	getAppointmentsHistory endpoint.Endpoint
	updateAppointment      endpoint.Endpoint
	cancelAppointment      endpoint.Endpoint
	deleteAppointment      endpoint.Endpoint
	getVCToken             endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		createAppointment:      kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.myappts.createAppointment"))(newEndpointCreateAppointment(s)),
		getAppointment:         kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.myappts.getAppointment"))(newEndpointGetAppointment(s)),
		getAppointmentsHistory: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.myappts.getAppointmentsHistory"))(newEndpointGetAppointmentsHistory(s)),
		updateAppointment:      kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.myappts.updateAppointment"))(newEndpointUpdateAppointment(s)),
		cancelAppointment:      kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.myappts.cancelAppointment"))(newEndpointCancelAppointment(s)),
		deleteAppointment:      kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.myappts.deleteAppointment"))(newEndpointDeleteAppointment(s)),
		getVCToken:             kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.myappts.getVCToken"))(newEndpointGetVCToken(s)),
	}
}

func newEndpointCreateAppointment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.CreateAppointment(ctx, request.(CreateAppointmentInput))
	}
}

func newEndpointGetAppointment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetAppointment(ctx, request.(GetAppointmentInput))
	}
}

func newEndpointGetAppointmentsHistory(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetAppointmentsHistory(ctx)
	}
}

func newEndpointUpdateAppointment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.UpdateAppointment(ctx, request.(UpdateAppointmentInput))
	}
}

func newEndpointCancelAppointment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.CancelAppointment(ctx, request.(CancelAppointmentInput))
	}
}

func newEndpointDeleteAppointment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.DeleteAppointment(ctx, request.(DeleteAppointmentInput))
	}
}

func newEndpointGetVCToken(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetVCToken(ctx, request.(GetVCTokenInput))
	}
}
