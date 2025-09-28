package dynamic

type contextKey string

var (
	ContextKeyUser = contextKey("user")
)

/*
func GetCurrentUser(ctx context.Context) *domain.User {
	user, ok := ctx.Value(ContextKeyUser).(*domain.User)
	if !ok {
		return nil
	}

	return user
}

func RequireAuthMiddleware() endpoint.Middleware {
	return func(next endpoint.Endpoint) endpoint.Endpoint {
		return func(ctx context.Context, request interface{}) (response interface{}, err error) {
			if GetCurrentUser(ctx) == nil {
				return nil, herodot.ErrUnauthorized
			}

			return next(ctx, request)
		}
	}
}
*/
