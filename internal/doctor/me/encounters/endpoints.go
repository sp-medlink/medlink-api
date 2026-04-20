package encounters

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	writeEncounter   endpoint.Endpoint
	getByAppointment endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		writeEncounter:   kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.encounters.writeEncounter"))(newWrite(s)),
		getByAppointment: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.encounters.getByAppointment"))(newGet(s)),
	}
}

func newWrite(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.WriteEncounter(ctx, request.(WriteEncounterInput))
	}
}

func newGet(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetByAppointment(ctx, request.(GetByAppointmentInput))
	}
}
