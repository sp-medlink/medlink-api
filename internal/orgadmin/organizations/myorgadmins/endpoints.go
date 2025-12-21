package myorgadmins

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	createOrgAdmin   endpoint.Endpoint
	getManyOrgAdmins endpoint.Endpoint
	deleteOrgAdmin   endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		createOrgAdmin:   kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.organizations.myorgadmins.createOrgAdmin"))(newEndpointCreateOrgAdmin(s)),
		getManyOrgAdmins: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.organizations.myorgadmins.getManyOrgAdmins"))(newEndpointGetManyOrgAdmins(s)),
		deleteOrgAdmin:   kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.organizations.myorgadmins.deleteOrgAdmin"))(newEndpointDeleteOrgAdmin(s)),
	}
}

func newEndpointCreateOrgAdmin(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.CreateOrgAdmin(ctx, request.(CreateOrgAdminInput))
	}
}

func newEndpointGetManyOrgAdmins(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyOrgAdmins(ctx, request.(GetManyOrgAdminsInput))
	}
}

func newEndpointDeleteOrgAdmin(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.DeleteOrgAdmin(ctx, request.(DeleteOrgAdminInput))
	}
}
