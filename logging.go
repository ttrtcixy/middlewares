package middlewares

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

type logAttrs struct {
	reqId     slog.Attr
	reqMethod slog.Attr
	reqPath   slog.Attr
	reqStatus slog.Attr
	reqTime   slog.Attr
}

type statusGetter interface {
	StatusCode() int
}

// Logging logs information about the request after it has been executed.
// If http.ResponseWriter implements: StatusCode() int - uses the sent status code, otherwise 0.
func Logging(log *slog.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t := time.Now()
			next.ServeHTTP(w, r)

			var statusCode int
			if cw, ok := w.(statusGetter); ok {
				statusCode = cw.StatusCode()
			}

			la := logAttrs{
				reqMethod: slog.String("method", r.Method),
				reqPath:   slog.String("path", r.URL.Path),
				reqStatus: slog.Int("status", statusCode),
				reqTime:   slog.Duration("duration", time.Since(t)),
			}

			switch {
			case statusCode == 0:
				logRequest(r.Context(), log, slog.LevelWarn, "Unknown request status, status code not defined", la)
			case statusCode >= 500:
				logRequest(r.Context(), log, slog.LevelError, "Inbound request failed", la)
			case statusCode >= 400:
				logRequest(r.Context(), log, slog.LevelWarn, "Inbound request client error", la)
			default:
				logRequest(r.Context(), log, slog.LevelInfo, "Inbound request handled", la)
			}

		})
	}
}

func logRequest(ctx context.Context, log *slog.Logger, level slog.Level, msg string, attrs logAttrs) {
	log.LogAttrs(ctx, level, msg, attrs.reqId, attrs.reqMethod, attrs.reqPath, attrs.reqStatus, attrs.reqTime)
}
