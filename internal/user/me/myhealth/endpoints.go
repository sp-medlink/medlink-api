package myhealth

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getMyHealth    endpoint.Endpoint
	updateMyHealth endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getMyHealth:    kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.myhealth.getMyHealth"))(newGetMyHealth(s)),
		updateMyHealth: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.myhealth.updateMyHealth"))(newUpdateMyHealth(s)),
	}
}

func newGetMyHealth(s Service) endpoint.Endpoint {
	return func(ctx context.Context, _ interface{}) (interface{}, error) {
		return s.GetMyHealth(ctx)
	}
}

func newUpdateMyHealth(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.UpdateMyHealth(ctx, request.(UpdateMyHealthInput))
	}
}
