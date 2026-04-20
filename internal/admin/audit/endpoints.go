package audit

import (
	"context"

	"github.com/go-kit/kit/endpoint"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

type endpoints struct {
	getManyAuditLogs endpoint.Endpoint
}

func MakeEndpoints(s Service, middlewares ...endpoint.Middleware) endpoints {
	return endpoints{
		getManyAuditLogs: kithelper.ChainMiddlewares(middlewares, kithelper.OperationNameMiddleware("admin.audit.getManyAuditLogs"))(newEndpointGetManyAuditLogs(s)),
	}
}

func newEndpointGetManyAuditLogs(s Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		return s.GetManyAuditLogs(ctx, request.(GetManyAuditLogsInput))
	}
}
