package docappts

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getDoctorAppointmentsFromToday endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getDoctorAppointmentsFromToday: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.doctors.docappts.getDoctorAppointmentsFromToday"))(newEndpointGetAppointmentsHistory(s)),
	}
}

func newEndpointGetAppointmentsHistory(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetDoctorAppointmentsFromToday(ctx, request.(GetDoctorAppointmentsFromTodayInput))
	}
}
