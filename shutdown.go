package middlewares

import (
	"context"
	"net/http"
)

// SoftShutdown stops idle requests that may come to life during server shutdown.
func SoftShutdown(appCtx context.Context) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-appCtx.Done(): // if the application stops, but the idle connection suddenly starts writing
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Connection", "close")
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"message": "server shutting down"}`))
				return
			default:
				next.ServeHTTP(w, r)
			}
		})
	}
}
