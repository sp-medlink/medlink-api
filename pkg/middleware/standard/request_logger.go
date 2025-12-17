package standard

import (
	"net/http"
)

type responseRecorder struct {
	http.ResponseWriter
	status       int
	bytesWritten int
}

func (r *responseRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	n, err := r.ResponseWriter.Write(b)
	r.bytesWritten += n
	return n, err
}

func (m *middleware) RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rr := &responseRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rr, r)

		m.logger.Info("HTTP Request",
			"method", r.Method,
			"URL", r.URL.Path,
			"protocol", r.Proto,
			"status code", rr.status,
			"response size (bytes)", rr.bytesWritten,
		)

		next.ServeHTTP(w, r)
	})
}
