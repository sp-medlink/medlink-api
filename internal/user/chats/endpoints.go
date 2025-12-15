package chats

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	createChat          endpoint.Endpoint
	getManyChats        endpoint.Endpoint
	getChat             endpoint.Endpoint
	deleteChat          endpoint.Endpoint
	sendChatMessage     endpoint.Endpoint
	getManyChatMessages endpoint.Endpoint
	updateChatMessage   endpoint.Endpoint
	deleteChatMessage   endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		createChat:          kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("chats.createChat"))(newEndpointCreateChat(s)),
		getManyChats:        kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("chats.getManyChats"))(newEndpointGetManyChats(s)),
		getChat:             kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("chats.getChat"))(newEndpointGetChat(s)),
		deleteChat:          kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("chats.deleteChat"))(newEndpointDeleteChat(s)),
		sendChatMessage:     kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("chats.sendChatMessage"))(newEndpointSendChatMessage(s)),
		getManyChatMessages: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("chats.getManyChatMessages"))(newEndpointGetManyChatMessages(s)),
		updateChatMessage:   kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("chats.updateChatMessage"))(newEndpointUpdateChatMessage(s)),
		deleteChatMessage:   kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("chats.deleteChatMessage"))(newEndpointDeleteChatMessage(s)),
	}
}

func newEndpointCreateChat(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.CreateChat(ctx, request.(CreateChatInput))
	}
}

func newEndpointGetManyChats(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyChats(ctx)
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

func newEndpointSendChatMessage(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.SendChatMessage(ctx, request.(SendChatMessageInput))
	}
}

func newEndpointGetManyChatMessages(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyChatMessages(ctx, request.(GetManyChatMessagesInput))
	}
}

func newEndpointUpdateChatMessage(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.UpdateChatMessage(ctx, request.(UpdateChatMessageInput))
	}
}

func newEndpointDeleteChatMessage(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.DeleteChatMessage(ctx, request.(DeleteChatMessageInput))
	}
}
