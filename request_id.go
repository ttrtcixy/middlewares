package middlewares

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
)

type AppendAttrsToCtx func(ctx context.Context, attrs ...slog.Attr) context.Context

// RequestID gets or generates the request id and sends it to the user.
// If the logger being passed implements receiving attributes through the context: AppendAttrsToCtx(ctx context.Context, attrs ...slog.Attr) context.Context - writes the request id to the context.
func RequestID(Append AppendAttrsToCtx) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// get request id
			reqID := r.Header.Get("X-Request-ID")

			if reqID == "" {
				// gen request_id
				reqID = uuid.NewString()
			}

			// send request_id to client
			w.Header().Set("X-Request-ID", reqID)

			// add request id to log message
			ctx := Append(r.Context(), slog.String("request_id", reqID))

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
