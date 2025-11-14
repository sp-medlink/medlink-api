package schedulemgmt

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	createDoctorSchedule   endpoint.Endpoint
	getManyDoctorsSchedule endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		createDoctorSchedule:   kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("schedulemgmt.createDoctorSchedule"))(newEndpointCreateDoctorSchedule(s)),
		getManyDoctorsSchedule: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("schedulemgmt.getManyDoctorsScheduleHandler"))(newEndpointGetManyDoctorsSchedule(s)),
	}
}

func newEndpointCreateDoctorSchedule(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.CreateDoctorSchedule(ctx, request.(CreateDoctorScheduleInput))
	}
}

func newEndpointGetManyDoctorsSchedule(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyDoctorsSchedule(ctx, request.(GetManyDoctorsScheduleInput))
	}
}
