package myverification

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getVerification endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getVerification: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.myverification.getVerification"))(newEndpointGetVerification(s)),
	}
}

func newEndpointGetVerification(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetVerification(ctx)
	}
}
