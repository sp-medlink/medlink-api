package dynamic

import (
	"context"
	"fmt"

	"github.com/go-kit/kit/endpoint"
)

func RBACMiddleware(roles ...string) endpoint.Middleware {
	return func(next endpoint.Endpoint) endpoint.Endpoint {
		return func(ctx context.Context, request interface{}) (response interface{}, err error) {
			if len(roles) == 0 {
				return nil, fmt.Errorf("[RBAC ERROR]: no roles provided")
			}

			/*
					user := GetCurrentUser(ctx)

					for _, role := range roles {
						if user.Role == role {
							return next(ctx, request)
						}
					}

				return nil, herodot.ErrForbidden.WithReason(fmt.Sprintf("Required role(s): %s, received role: %s", roles, user.Role))
			*/

			return nil, nil
		}
	}
}
