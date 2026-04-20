package patienthealth

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getByAppointment endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getByAppointment: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.patienthealth.getByAppointment"))(newGet(s)),
	}
}

func newGet(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetByAppointment(ctx, request.(GetByAppointmentInput))
	}
}
