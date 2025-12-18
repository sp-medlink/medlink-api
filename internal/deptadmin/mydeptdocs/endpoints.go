package mydeptdocs

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getDoctorDepartment      endpoint.Endpoint
	getManyDoctorDepartments endpoint.Endpoint
	removeDoctorDepartment   endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getDoctorDepartment:      kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("deptadmin.mydeptdocs.getDoctorDepartment"))(newEndpointGetDoctorDepartment(s)),
		getManyDoctorDepartments: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("deptadmin.mydeptdocs.getManyDoctorDepartments"))(newEndpointGetManyDoctorDepartments(s)),
		removeDoctorDepartment:   kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("deptadmin.mydeptdocs.removeDoctorDepartment"))(newEndpointRemoveDoctorDepartment(s)),
	}
}

func newEndpointGetDoctorDepartment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetDoctorDepartment(ctx, request.(GetDoctorDepartmentInput))
	}
}

func newEndpointGetManyDoctorDepartments(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyDoctorDepartments(ctx, request.(GetManyDoctorDepartmentsInput))
	}
}

func newEndpointRemoveDoctorDepartment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.RemoveDoctorDepartment(ctx, request.(RemoveDoctorDepartmentInput))
	}
}
