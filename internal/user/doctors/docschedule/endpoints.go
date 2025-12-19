package docschedule

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getManyDoctorsSchedule endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getManyDoctorsSchedule: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.doctors.docschedule.getManyDoctorsSchedule"))(newEndpointGetManyDoctorsSchedule(s)),
	}
}

func newEndpointGetManyDoctorsSchedule(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyDoctorsSchedule(ctx, request.(GetManyDoctorsScheduleInput))
	}
}
