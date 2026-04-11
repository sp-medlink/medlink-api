package mydeptmgmt

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getDepartment       endpoint.Endpoint
	updateDepartment    endpoint.Endpoint
	setDepartmentStatus endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getDepartment:       kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("deptadmin.departments.mydeptmgmt.getDepartment"))(newEndpointGetDepartment(s)),
		updateDepartment:    kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("deptadmin.departments.mydeptmgmt.updateDepartment"))(newEndpointUpdateDepartment(s)),
		setDepartmentStatus: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("deptadmin.departments.mydeptmgmt.setDepartmentStatus"))(newEndpointSetDepartmentStatus(s)),
	}
}

func newEndpointGetDepartment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetDepartment(ctx, request.(GetDepartmentInput))
	}
}

func newEndpointSetDepartmentStatus(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.SetDepartmentActiveStatus(ctx, request.(SetDepartmentActiveStatusInput))
	}
}

func newEndpointUpdateDepartment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.UpdateDepartment(ctx, request.(UpdateDepartmentInput))
	}
}
