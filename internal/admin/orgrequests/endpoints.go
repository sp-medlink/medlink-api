package orgrequests

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	createORStatus     endpoint.Endpoint
	getOrgRequest      endpoint.Endpoint
	getManyOrgRequests endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		createORStatus:     kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("admin.organizations.orgrequests.createOrganization"))(newEndpointCreateOrganization(s)),
		getOrgRequest:      kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("admin.organizations.orgrequests.getOrgRequest"))(newEndpointGetOrgRequest(s)),
		getManyOrgRequests: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("admin.organizations.orgrequests.getManyOrgRequests"))(newEndpointGetManyOrgRequests(s)),
	}
}

func newEndpointCreateOrganization(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.CreateORStatus(ctx, request.(CreateOrganizationInput))
	}
}

func newEndpointGetOrgRequest(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetOrgRequest(ctx, request.(GetOrgRequestInput))
	}
}

func newEndpointGetManyOrgRequests(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyOrgRequests(ctx)
	}
}
