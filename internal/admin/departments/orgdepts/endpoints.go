package orgdepts

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getDepartment      endpoint.Endpoint
	getManyDepartments endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getDepartment:      kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("admin.departments.orgdepts.getDepartment"))(newEndpointGetDepartment(s)),
		getManyDepartments: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("admin.departments.orgdepts.getManyDepartments"))(newEndpointGetManyDepartments(s)),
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
