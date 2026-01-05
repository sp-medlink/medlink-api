package vcalls

import (
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
)

func RegisterHTTPHandlers(router *mux.Router, options ...kithttp.ServerOption) {
	// TODO:
	// GET /video-calls/{call_id}
	// POST /video-calls/{call_id}/join
	// POST /video-calls/{call_id}/leave
}
