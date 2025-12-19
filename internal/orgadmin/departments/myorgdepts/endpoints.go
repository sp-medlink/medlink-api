package myorgdepts

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	createDepartment   endpoint.Endpoint
	getDepartment      endpoint.Endpoint
	getManyDepartments endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		createDepartment:   kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.departments.myorgdepts.createDepartment"))(newEndpointCreateDepartment(s)),
		getDepartment:      kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.departments.myorgdepts.getDepartment"))(newEndpointGetDepartment(s)),
		getManyDepartments: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.departments.myorgdepts.getManyDepartments"))(newEndpointGetManyDepartments(s)),
	}
}

func newEndpointCreateDepartment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.CreateDepartment(ctx, request.(CreateDepartmentInput))
	}
}

func newEndpointGetDepartment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetDepartment(ctx, request.(GetDepartmentInput))
	}
}

func newEndpointGetManyDepartments(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyDepartments(ctx, request.(GetManyDepartmentsInput))
	}
}
