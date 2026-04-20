package mynotifications

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	list        endpoint.Endpoint
	unreadCount endpoint.Endpoint
	markRead    endpoint.Endpoint
	markAllRead endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		list:        kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.mynotifications.list"))(newList(s)),
		unreadCount: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.mynotifications.unreadCount"))(newUnreadCount(s)),
		markRead:    kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.mynotifications.markRead"))(newMarkRead(s)),
		markAllRead: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.mynotifications.markAllRead"))(newMarkAllRead(s)),
	}
}

func newList(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.List(ctx, request.(ListInput))
	}
}

func newUnreadCount(s Service) endpoint.Endpoint {
	return func(ctx context.Context, _ interface{}) (interface{}, error) {
		return s.UnreadCount(ctx)
	}
}

func newMarkRead(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.MarkRead(ctx, request.(MarkReadInput))
	}
}

func newMarkAllRead(s Service) endpoint.Endpoint {
	return func(ctx context.Context, _ interface{}) (interface{}, error) {
		return nil, s.MarkAllRead(ctx)
	}
}
