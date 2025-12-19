package doctors

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getDoctor      endpoint.Endpoint
	getManyDoctors endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getDoctor:      kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.doctors.doctors.getDoctor"))(newEndpointGetDoctor(s)),
		getManyDoctors: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.doctors.doctors.getManyDoctors"))(newEndpointGetManyDoctors(s)),
	}
}

func newEndpointGetDoctor(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetDoctorDepartment(ctx, request.(GetDoctorDepartmentInput))
	}
}

func newEndpointGetManyDoctors(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyDoctorDepartments(ctx, request.(GetManyDoctorDepartmentsInput))
	}
}
