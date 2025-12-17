package orgmgmt

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	createOrganization   endpoint.Endpoint
	getOrganization      endpoint.Endpoint
	getManyOrganizations endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		createOrganization:   kithelper.ChainMiddlewares([]endpoint.Middleware{middlewares[0]}, kithelper.OperationNameMiddleware("orgadmin.orgmgmt.createOrganization"))(newEndpointCreateOrganization(s)),
		getOrganization:      kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.orgmgmt.getOrganization"))(newEndpointGetOrganization(s)),
		getManyOrganizations: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.orgmgmt.getManyOrganizations"))(newEndpointGetManyOrganizations(s)),
	}
}

func newEndpointCreateOrganization(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.CreateOrganization(ctx, request.(CreateOrganizationInput))
	}
}

func newEndpointGetOrganization(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetOrganization(ctx, request.(GetOrganizationInput))
	}
}

func newEndpointGetManyOrganizations(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyOrganizations(ctx)
	}
}
