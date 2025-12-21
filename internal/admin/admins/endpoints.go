package admins

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	createAdmin   endpoint.Endpoint
	getManyAdmins endpoint.Endpoint
	deleteAdmin   endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		createAdmin:   kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("admin.admins.createAdmin"))(newEndpointCreateUser(s)),
		getManyAdmins: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("admin.admins.getManyAdmins"))(newEndpointGetManyAdmins(s)),
		deleteAdmin:   kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("admin.admins.deleteAdmin"))(newEndpointDeleteAdmin(s)),
	}
}

func newEndpointCreateUser(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.CreateAdmin(ctx, request.(CreateAdminInput))
	}
}

func newEndpointGetManyAdmins(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyAdmins(ctx)
	}
}

func newEndpointDeleteAdmin(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.DeleteAdmin(ctx, request.(DeleteAdminInput))
	}
}
