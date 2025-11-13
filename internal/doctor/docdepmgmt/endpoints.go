package docdepmgmt

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	createDoctorDepartment    endpoint.Endpoint
	getDoctorDepartment       endpoint.Endpoint
	getManyDoctorsDepartments endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		createDoctorDepartment:    kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("docdepmgmt.createDoctorDepartment"))(newEndpointCreateDoctorDepartment(s)),
		getDoctorDepartment:       kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("docdepmgmt.getDoctorDepartment"))(newEndpointGetDoctorDepartment(s)),
		getManyDoctorsDepartments: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("docdepmgmt.getManyDoctorsDepartments"))(newEndpointGetManyDoctorsDepartments(s)),
	}
}

func newEndpointCreateDoctorDepartment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.CreateDoctorDepartment(ctx, request.(CreateDoctorDepartmentInput))
	}
}

func newEndpointGetDoctorDepartment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetDoctorDepartment(ctx, request.(GetDoctorDepartmentInput))
	}
}

func newEndpointGetManyDoctorsDepartments(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyDoctorsDepartments(ctx)
	}
}
