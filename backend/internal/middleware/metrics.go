package middleware

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/FGPF0307/omnishelf/backend/internal/metrics"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (sr *statusRecorder) WriteHeader(code int) {
	sr.status = code
	sr.ResponseWriter.WriteHeader(code)
}

// ObserveRequests mencatat log ringkas serta metrik Prometheus untuk setiap request HTTP.
func ObserveRequests(reg *metrics.Registry) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)

			dur := time.Since(start)
			pattern := r.URL.Path
			if rctx := chi.RouteContext(r.Context()); rctx != nil {
				if p := rctx.RoutePattern(); p != "" {
					pattern = p
				}
			}

			if reg != nil {
				reg.ObserveHTTP(r.Method, pattern, rec.status, dur)
			}
			if pattern != "/metrics" && pattern != "/api/health" {
				log.Printf("%s %s %d (%s)", r.Method, r.URL.Path, rec.status, dur.Round(time.Millisecond))
			}
		})
	}
}
