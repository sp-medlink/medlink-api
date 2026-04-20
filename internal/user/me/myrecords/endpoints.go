package myrecords

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getEncounterByAppt     endpoint.Endpoint
	getPrescriptionsByAppt endpoint.Endpoint
	getAllPrescriptions    endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getEncounterByAppt:     kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.myrecords.getEncounter"))(newEnc(s)),
		getPrescriptionsByAppt: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.myrecords.getPrescriptionsByAppt"))(newRxByAppt(s)),
		getAllPrescriptions:    kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.myrecords.getAllPrescriptions"))(newRxAll(s)),
	}
}

func newEnc(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetEncounterByAppointment(ctx, request.(GetByApptInput))
	}
}

func newRxByAppt(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetPrescriptionsByAppointment(ctx, request.(GetByApptInput))
	}
}

func newRxAll(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetAllPrescriptions(ctx, request.(GetAllPrescriptionsInput))
	}
}
