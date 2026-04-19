package ddrequests

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	createDoctorDepartment endpoint.Endpoint
	getDDRequest           endpoint.Endpoint
	getManyDDRequests      endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		createDoctorDepartment: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.organizations.ddrequests.createDoctorDepartment"))(newEndpointCreateDoctorDepartment(s)),
		getDDRequest:           kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.organizations.ddrequests.getDDRequest"))(newEndpointGetDDRequest(s)),
		getManyDDRequests:      kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.organizations.ddrequests.getManyDDRequests"))(newEndpointGetManyDDRequests(s)),
	}
}

func newEndpointCreateDoctorDepartment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.CreateDoctorDepartment(ctx, request.(CreateDoctorDepartmentInput))
	}
}

func newEndpointGetDDRequest(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetDDRequest(ctx, request.(GetDDRequestInput))
	}
}

func newEndpointGetManyDDRequests(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyDDRequests(ctx, request.(GetManyDDRequestsInput))
	}
}
