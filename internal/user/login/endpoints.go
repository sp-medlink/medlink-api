package login

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	signUp endpoint.Endpoint
	signIn endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		signUp: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.login.signUp"))(newEndpointSignUp(s)),
		signIn: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.login.signIn"))(newEndpointSignIn(s)),
	}
}

func newEndpointSignUp(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.SignUp(ctx, request.(SignUpInput))
	}
}

func newEndpointSignIn(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.SignIn(ctx, request.(SignInInput))
	}
}
