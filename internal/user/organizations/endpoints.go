package organizations

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getOrganization      endpoint.Endpoint
	getManyOrganizations endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getOrganization:      kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.organizations.getOrganization"))(newEndpointGetOrganization(s)),
		getManyOrganizations: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.organizations.getManyOrganizations"))(newEndpointGetManyOrganizations(s)),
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
