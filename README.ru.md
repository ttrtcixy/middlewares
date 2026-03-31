# middlewares

Небольшой набор HTTP middleware для `net/http`.

## Что делает

- `RequestID(log)` - читает `X-Request-ID` из заголовков запроса или генерирует его, возвращает в заголовках ответа и добавляет в контекст логирования, если обработчик логгера это поддерживает.
- `Logging(log)` - логирует метод, путь, статус-код и длительность после выполнения обработчика.
- `Recovery(log)` - перехватывает panic, пишет детали panic в логи и отвечает `500` и `{"error": "server error"}`.
- `SoftShutdown(appCtx)` - во время остановки приложения возвращает `503` и `{"message": "server shutting down"}` для внезапно активировавшихся idle-соединений.
- `WrapWriter` - оборачивает `http.ResponseWriter`, чтобы отслеживать финальный статус-код (и сохранять поведение `Flusher`/`Pusher`/`Hijacker`, когда доступно).

## Пример использования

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
