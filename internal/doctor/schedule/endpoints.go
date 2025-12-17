package schedule

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	createSchedule  endpoint.Endpoint
	getManySchedule endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		createSchedule:  kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.schedule.createSchedule"))(newEndpointCreateSchedule(s)),
		getManySchedule: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.schedule.getManyScheduleHandler"))(newEndpointGetManySchedule(s)),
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
