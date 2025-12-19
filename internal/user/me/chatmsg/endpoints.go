package chatmsg

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	sendChatMessage     endpoint.Endpoint
	getManyChatMessages endpoint.Endpoint
	updateChatMessage   endpoint.Endpoint
	deleteChatMessage   endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		sendChatMessage:     kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.chatmsg.sendChatMessage"))(newEndpointSendChatMessage(s)),
		getManyChatMessages: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.chatmsg.getManyChatMessages"))(newEndpointGetManyChatMessages(s)),
		updateChatMessage:   kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.chatmsg.updateChatMessage"))(newEndpointUpdateChatMessage(s)),
		deleteChatMessage:   kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("user.me.chatmsg.deleteChatMessage"))(newEndpointDeleteChatMessage(s)),
	}
}

func newEndpointSendChatMessage(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.SendChatMessage(ctx, request.(SendChatMessageInput))
	}
}

func newEndpointGetManyChatMessages(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyChatMessages(ctx, request.(GetManyChatMessagesInput))
	}
}

func newEndpointUpdateChatMessage(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.UpdateChatMessage(ctx, request.(UpdateChatMessageInput))
	}
}

func newEndpointDeleteChatMessage(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return nil, s.DeleteChatMessage(ctx, request.(DeleteChatMessageInput))
	}
}
