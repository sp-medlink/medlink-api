package mydeptdocs

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getDoctorDepartment             endpoint.Endpoint
	getManyDoctorDepartments        endpoint.Endpoint
	deleteDoctorDepartment          endpoint.Endpoint
	setDoctorDepartmentActiveStatus endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getDoctorDepartment:             kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("deptadmin.doctors.mydeptdocs.getDoctorDepartment"))(newEndpointGetDoctorDepartment(s)),
		getManyDoctorDepartments:        kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("deptadmin.doctors.mydeptdocs.getManyDoctorDepartments"))(newEndpointGetManyDoctorDepartments(s)),
		deleteDoctorDepartment:          kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("deptadmin.doctors.mydeptdocs.deleteDoctorDepartment"))(newEndpointDeleteDoctorDepartment(s)),
		setDoctorDepartmentActiveStatus: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("deptadmin.doctors.mydeptdocs.setDoctorDepartmentActiveStatus"))(newEndpointSetDoctorDepartmentActiveStatus(s)),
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

func newEndpointDeleteDoctorDepartment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.DeleteDoctorDepartment(ctx, request.(DeleteDoctorDepartmentInput))
	}
}

func newEndpointSetDoctorDepartmentActiveStatus(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.SetDoctorDepartmentActiveStatus(ctx, request.(SetDoctorDepartmentActiveStatusInput))
	}
}
