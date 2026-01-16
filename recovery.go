package middlewares

import (
	"log/slog"
	"net/http"
	"runtime/debug"
)

// Recovery - recovery and logging after a panic.
func Recovery(log *slog.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					var panicMsg slog.Attr

					switch msg := err.(type) {
					case error:
						panicMsg = slog.String("error", msg.Error())
					case string:
						panicMsg = slog.String("error", msg)
					default:
						panicMsg = slog.Any("error", msg)
					}

					log.LogAttrs(r.Context(), slog.LevelError, "Recovery caught a panic",
						panicMsg,
						slog.String("stack", string(debug.Stack())),
					)

					w.Header().Set("Content-Type", "application/json")
					// may cause an error log, since the http code may already be sent
					w.WriteHeader(http.StatusInternalServerError)

					_, _ = w.Write([]byte(`{"error": "server error"}`))
				}

			}()
			next.ServeHTTP(w, r)
		})
	}
}
