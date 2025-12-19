package chats

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	createChat   endpoint.Endpoint
	getManyChats endpoint.Endpoint
	getChat      endpoint.Endpoint
	deleteChat   endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		createChat:   kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.chats.createChat"))(newEndpointCreateChat(s)),
		getManyChats: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.chats.getManyChats"))(newEndpointGetManyChats(s)),
		getChat:      kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.chats.getChat"))(newEndpointGetChat(s)),
		deleteChat:   kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("doctor.me.chats.deleteChat"))(newEndpointDeleteChat(s)),
	}
}

func newEndpointCreateChat(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.CreateChat(ctx, request.(CreateChatInput))
	}
}

func newEndpointGetManyChats(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyChats(ctx, request.(GetManyChatsInput))
	}
}

func newEndpointGetChat(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetChat(ctx, request.(GetChatInput))
	}
}

func newEndpointDeleteChat(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.DeleteChat(ctx, request.(DeleteChatInput))
	}
}
