package auth

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	signIn endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		signIn: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("auth.signIn"))(newEndpointSignIn(s)),
	}
}

func newEndpointSignIn(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.SignIn(ctx, request.(SignInInput))
	}
}
