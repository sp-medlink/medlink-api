package prescriptions

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	createPrescription   endpoint.Endpoint
	getManyByAppointment endpoint.Endpoint
	deletePrescription   endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		createPrescription:   kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.prescriptions.create"))(newCreate(s)),
		getManyByAppointment: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.prescriptions.getMany"))(newGetMany(s)),
		deletePrescription:   kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.prescriptions.delete"))(newDelete(s)),
	}
}

func newCreate(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.CreatePrescription(ctx, request.(CreateInput))
	}
}

func newGetMany(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyByAppointment(ctx, request.(GetByApptInput))
	}
}

func newDelete(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.DeletePrescription(ctx, request.(DeleteInput))
	}
}
