package httpapi

import (
	"log/slog"
	"net/http"
	"time"
)

// requestLogger writes one log line per request with method, path, status
// and duration.
type requestLogger struct {
	next   http.Handler
	logger *slog.Logger
}

func newRequestLogger(next http.Handler, logger *slog.Logger) *requestLogger {
	return &requestLogger{next: next, logger: logger}
}

func (m *requestLogger) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	recorder := newStatusRecorder(w)

	m.next.ServeHTTP(recorder, r)

	m.logger.Info("request",
		"method", r.Method,
		"path", r.URL.Path,
		"status", recorder.status,
		"duration_ms", time.Since(start).Milliseconds(),
	)
}

// panicRecoverer turns a handler panic into a JSON 500 and logs it.
// Without it, net/http drops the connection without sending a response.
type panicRecoverer struct {
	next   http.Handler
	logger *slog.Logger
}

func newPanicRecoverer(next http.Handler, logger *slog.Logger) *panicRecoverer {
	return &panicRecoverer{next: next, logger: logger}
}

func (m *panicRecoverer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer m.handlePanic(w, r)
	m.next.ServeHTTP(w, r)
}

// handlePanic must be called with defer, because recover only works inside
// a deferred call.
func (m *panicRecoverer) handlePanic(w http.ResponseWriter, r *http.Request) {
	value := recover()
	if value == nil {
		return
	}

	m.logger.Error("panic recovered", "panic", value, "path", r.URL.Path)
	writeError(w, http.StatusInternalServerError, "internal_error", "unexpected error")
}

// statusRecorder embeds http.ResponseWriter and overrides only WriteHeader,
// to remember the status for the request logger. It starts at 200, which is
// what net/http sends when a handler writes a body without a status.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func newStatusRecorder(w http.ResponseWriter) *statusRecorder {
	return &statusRecorder{ResponseWriter: w, status: http.StatusOK}
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}
