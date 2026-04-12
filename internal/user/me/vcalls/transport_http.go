package vcalls

import (
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
)

func RegisterHTTPHandlers(router *mux.Router, options ...kithttp.ServerOption) {
	// TODO: [endpoints] 1) GET /video-calls/{call_id}
	// 2) POST /video-calls/{call_id}/join
	// 3) POST /video-calls/{call_id}/leave
}
