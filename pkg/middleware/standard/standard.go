package standard

import (
	"log/slog"

	"github.com/sp-medlink/medlink-api/internal/user/auth"
)

type middleware struct {
	service auth.Service
	logger  *slog.Logger
}

func NewMiddleware(s auth.Service, logger *slog.Logger) *middleware {
	return &middleware{
		service: s,
		logger:  logger,
	}
}
