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
	getOrgRequest         endpoint.Endpoint
	getManyOrgRequests    endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		createOrganization:    kithelper.ChainMiddlewares(middlewares[0:1], kithelper.OperationNameMiddleware("orgadmin.organizations.myorgmgmt.createOrganization"))(newEndpointCreateOrganization(s)),
		getOrganization:       kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.organizations.myorgmgmt.getOrganization"))(newEndpointGetOrganization(s)),
		getManyOrganizations:  kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.organizations.myorgmgmt.getManyOrganizations"))(newEndpointGetManyOrganizations(s)),
		updateOrganization:    kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.organizations.myorgmgmt.updateOrganization"))(newEndpointUpdateOrganization(s)),
		deleteOrganization:    kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.organizations.myorgmgmt.deleteOrganization"))(newEndpointDeleteOrganization(s)),
		setOrganizationStatus: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.organizations.myorgmgmt.setOrganizationStatus"))(newEndpointSetOrganizationStatus(s)),
		getOrgRequest:         kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.organizations.myorgmgmt.getOrgRequest"))(newEndpointGetOrgRequest(s)),
		getManyOrgRequests:    kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("orgadmin.organizations.myorgmgmt.getManyOrgRequests"))(newEndpointGetManyOrgRequests(s)),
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
		return nil, s.SetOrganizationActiveStatus(ctx, request.(SetOrganizationActiveStatusInput))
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
