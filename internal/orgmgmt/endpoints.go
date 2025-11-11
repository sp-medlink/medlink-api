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
	createOrgMiddle := []endpoint.Middleware{middlewares[0]}
	return endpoints{
		createOrganization:   kithelper.ChainMiddlewares(createOrgMiddle, kithelper.OperationNameMiddleware("orgmgmt.createOrganization"))(newEndpointCreateOrganization(s)),
		getOrganization:      kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgmgmt.getOrganization"))(newEndpointGetOrganization(s)),
		getManyOrganizations: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgmgmt.getManyOrganizations"))(newEndpointGetManyOrganizations(s)),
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
