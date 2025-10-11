package orgmembers

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getManyOrganizationMembers endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getManyOrganizationMembers: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgmembers.getManyOrganizationMembers"))(newEndpointGetManyOrganizationMembers(s)),
	}
}

func newEndpointGetManyOrganizationMembers(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyOrganizationMembers(ctx, request.(GetManyOrganizationMembersInput))
	}
}
