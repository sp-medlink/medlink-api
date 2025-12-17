package users

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getUser endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getUser: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.users.getUser"))(newEndpointGetUser(s)),
	}
}

func newEndpointGetUser(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetUser(ctx, request.(GetUserInput))
	}
}
