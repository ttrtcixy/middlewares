# middlewares

Small collection of HTTP middlewares for `net/http`.

Russian version: [README.ru.md](./README.ru.md)

## What it does

- `RequestID(log)` - reads `X-Request-ID` from request headers or generates one, returns it in response headers, and adds it to logging context when supported by logger handler.
- `Logging(log)` - logs request method, path, status code, and duration after handler execution.
- `Recovery(log)` - catches panics, writes panic details to logs, and responds with `500` and `{"error": "server error"}`.
- `SoftShutdown(appCtx)` - during app shutdown returns `503` and `{"message": "server shutting down"}` for newly activated idle connections.
- `WrapWriter` - wraps `http.ResponseWriter` to track final status code (and keep `Flusher`/`Pusher`/`Hijacker` behavior when available).

## Usage example

```go
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/ttrtcixy/middlewares"
)

func chain(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	appCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mux := http.NewServeMux()
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"message":"pong"}`))
	})

	handler := chain(
		mux,
		middlewares.SoftShutdown(appCtx),
		middlewares.Recovery(log),
		middlewares.WrapWriter,
		middlewares.RequestID(log),
		middlewares.Logging(log),
	)

	_ = http.ListenAndServe(":8080", handler)
}
```
