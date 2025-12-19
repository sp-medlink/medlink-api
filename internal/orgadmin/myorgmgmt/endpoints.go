package myorgmgmt

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	createOrganization    endpoint.Endpoint
	getOrganization       endpoint.Endpoint
	getManyOrganizations  endpoint.Endpoint
	updateOrganization    endpoint.Endpoint
	deleteOrganization    endpoint.Endpoint
	setOrganizationStatus endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		createOrganization:    kithelper.ChainMiddlewares([]endpoint.Middleware{middlewares[0]}, kithelper.OperationNameMiddleware("orgadmin.myorgmgmt.createOrganization"))(newEndpointCreateOrganization(s)),
		getOrganization:       kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.myorgmgmt.getOrganization"))(newEndpointGetOrganization(s)),
		getManyOrganizations:  kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.myorgmgmt.getManyOrganizations"))(newEndpointGetManyOrganizations(s)),
		updateOrganization:    kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.myorgmgmt.updateOrganization"))(newEndpointUpdateOrganization(s)),
		deleteOrganization:    kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.myorgmgmt.deleteOrganization"))(newEndpointDeleteOrganization(s)),
		setOrganizationStatus: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.myorgmgmt.setOrganizationStatus"))(newEndpointSetOrganizationStatus(s)),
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

func newEndpointUpdateOrganization(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.UpdateOrganization(ctx, request.(UpdateOrganizationInput))
	}
}

func newEndpointDeleteOrganization(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.DeleteOrganization(ctx, request.(DeleteOrganizationInput))
	}
}

func newEndpointSetOrganizationStatus(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.SetOrganizationStatus(ctx, request.(SetOrganizationStatusInput))
	}
}
