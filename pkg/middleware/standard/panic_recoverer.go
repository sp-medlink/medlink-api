package standard

import (
	"fmt"
	"net/http"

	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

func (m *middleware) PanicRecoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				w.Header().Set("Connection", "close")
				kithelper.WriteErrorInternalServer(m.logger, w, fmt.Errorf("[PANIC RECOVERER ERROR]: %s", err))
				return
			}
		}()

		next.ServeHTTP(w, r)
	})
}
