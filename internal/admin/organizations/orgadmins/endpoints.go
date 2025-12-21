package orgadmins

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getManyOrgAdmins endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getManyOrgAdmins: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("admin.organizations.orgadmins.getManyOrgAdmins"))(newEndpointGetManyOrgAdmins(s)),
	}
}

func newEndpointGetManyOrgAdmins(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyOrgAdmins(ctx, request.(GetManyOrgAdminsInput))
	}
}
