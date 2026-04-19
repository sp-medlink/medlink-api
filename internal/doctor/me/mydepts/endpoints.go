package mydepts

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	createDoctorDepartment          endpoint.Endpoint
	getDoctorDepartment             endpoint.Endpoint
	getManyDoctorsDepartments       endpoint.Endpoint
	updateDoctorDepartment          endpoint.Endpoint
	deleteDoctorDepartment          endpoint.Endpoint
	setDoctorDepartmentActiveStatus endpoint.Endpoint
	getDDRequest                    endpoint.Endpoint
	getManyDDRequests               endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		createDoctorDepartment:          kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.mydepts.createDoctorDepartment"))(newEndpointCreateDoctorDepartment(s)),
		getDoctorDepartment:             kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.mydepts.getDoctorDepartment"))(newEndpointGetDoctorDepartment(s)),
		getManyDoctorsDepartments:       kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.mydepts.getManyDoctorsDepartments"))(newEndpointGetManyDoctorsDepartments(s)),
		updateDoctorDepartment:          kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.mydepts.updateDoctorDepartment"))(newEndpointUpdateDoctorDepartment(s)),
		deleteDoctorDepartment:          kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.mydepts.deleteDoctorDepartment"))(newEndpointDeleteDoctorDepartment(s)),
		setDoctorDepartmentActiveStatus: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.mydepts.setDoctorDepartmentActiveStatus"))(newEndpointSetDoctorDepartmentActiveStatus(s)),
		getDDRequest:                    kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.mydepts.getDDRequest"))(newEndpointGetDDRequest(s)),
		getManyDDRequests:               kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.mydepts.getManyDDRequests"))(newEndpointGetManyDDRequests(s)),
	}
}

func newEndpointCreateDoctorDepartment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.CreateDoctorDepartment(ctx, request.(CreateDoctorDepartmentInput))
	}
}

func newEndpointGetDoctorDepartment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetDoctorDepartment(ctx, request.(GetDoctorDepartmentInput))
	}
}

func newEndpointGetManyDoctorsDepartments(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyDoctorDepartments(ctx)
	}
}

func newEndpointUpdateDoctorDepartment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.UpdateDoctorDepartment(ctx, request.(UpdateDoctorDepartmentInput))
	}
}

func newEndpointDeleteDoctorDepartment(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.DeleteDoctorDepartment(ctx, request.(DeleteDoctorDepartmentInput))
	}
}

func newEndpointSetDoctorDepartmentActiveStatus(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.SetDoctorDepartmentActiveStatus(ctx, request.(SetDoctorDepartmentActiveStatusInput))
	}
}

func newEndpointGetDDRequest(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetDDRequest(ctx, request.(GetDDRequestInput))
	}
}

func newEndpointGetManyDDRequests(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyDDRequests(ctx)
	}
}
