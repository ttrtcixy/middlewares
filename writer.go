package middlewares

import (
	"bufio"
	"net"
	"net/http"
)

type WrapResponseWriter interface {
	http.ResponseWriter
	StatusCode() int
}

type baseW struct {
	http.ResponseWriter
	statusCode  int
	writeHeader bool
}

func (bw *baseW) StatusCode() int {
	return bw.statusCode
}

func (bw *baseW) Write(b []byte) (int, error) {
	if !bw.writeHeader {
		bw.WriteHeader(http.StatusOK)
	}
	return bw.ResponseWriter.Write(b)
}

func (bw *baseW) WriteHeader(statusCode int) { // todo test
	if !bw.writeHeader {
		bw.writeHeader = true
		bw.statusCode = statusCode
		bw.ResponseWriter.WriteHeader(statusCode)
	}
}

type flushW struct {
	*baseW
	flusher http.Flusher
}

func (fw *flushW) Flush() {
	fw.flusher.Flush()
}

// flushPushW used for http ver 2
type flushPushW struct {
	*flushW
	pusher http.Pusher
}

func (fpw *flushPushW) Push(target string, opts *http.PushOptions) error {
	return fpw.pusher.Push(target, opts)
}

// flushHijackW used for http ver 1.1
type flushHijackW struct {
	*flushW
	hijacker http.Hijacker
}

func (fhw *flushHijackW) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return fhw.hijacker.Hijack()
}

func newCustomWriter(w http.ResponseWriter) WrapResponseWriter {
	bw := &baseW{ResponseWriter: w, statusCode: 200}

	if fl, ok := w.(http.Flusher); ok {
		fw := &flushW{baseW: bw, flusher: fl}

		// if http2
		if ph, ok := w.(http.Pusher); ok {
			return &flushPushW{flushW: fw, pusher: ph}
		} else if hj, ok := w.(http.Hijacker); ok { // if http1.1
			return &flushHijackW{flushW: fw, hijacker: hj}
		}
		return fw
	}

	return bw
}

// WrapWriter wrapping http.ResponseWriter allows you to track information about the recorded status code.
// Leaves the option to result in http.Pusher, http.Flusher, http.Hijacker.
func WrapWriter(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(newCustomWriter(w), r)
	})
}
