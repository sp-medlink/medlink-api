package mysched

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	createSchedule    endpoint.Endpoint
	getManySchedule   endpoint.Endpoint
	updateSchedule    endpoint.Endpoint
	deleteSchedule    endpoint.Endpoint
	setScheduleStatus endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		createSchedule:    kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.mysched.createSchedule"))(newEndpointCreateSchedule(s)),
		getManySchedule:   kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.mysched.getManyScheduleHandler"))(newEndpointGetManySchedule(s)),
		updateSchedule:    kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.mysched.updateSchedule"))(newEndpointUpdateSchedule(s)),
		deleteSchedule:    kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.mysched.deleteSchedule"))(newEndpointDeleteSchedule(s)),
		setScheduleStatus: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.mysched.setScheduleStatus"))(newEndpointSetScheduleStatus(s)),
	}
}

func newEndpointCreateSchedule(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.CreateSchedule(ctx, request.(CreateScheduleInput))
	}
}

func newEndpointGetManySchedule(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManySchedule(ctx, request.(GetManyScheduleInput))
	}
}

func newEndpointUpdateSchedule(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.UpdateSchedule(ctx, request.(UpdateScheduleInput))
	}
}

func newEndpointDeleteSchedule(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.DeleteSchedule(ctx, request.(DeleteScheduleInput))
	}
}

func newEndpointSetScheduleStatus(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.SetScheduleActiveStatus(ctx, request.(SetScheduleActiveStatusInput))
	}
}
