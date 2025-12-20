package mydocschedule

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getManySchedule endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getManySchedule: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("deptadmin.doctors.mydocschedule.getManyScheduleHandler"))(newEndpointGetManySchedule(s)),
	}
}

func newEndpointGetManySchedule(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManySchedule(ctx, request.(GetManyScheduleInput))
	}
}
