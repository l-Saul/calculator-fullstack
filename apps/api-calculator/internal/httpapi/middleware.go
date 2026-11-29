package httpapi

import (
	"log/slog"
	"net/http"
	"path"
	"time"
)

type canonicalPathGuard struct {
	next http.Handler
}

// newCanonicalPathGuard returns a handler that answers 404 in JSON to paths
// that are not in canonical form, such as /api/v1//add or /api/v1/../add.
// net/http would answer them with a redirect and an HTML body, which breaks
// the rule that every response is JSON.
func newCanonicalPathGuard(next http.Handler) http.Handler {
	return &canonicalPathGuard{next: next}
}

func (g *canonicalPathGuard) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != path.Clean(r.URL.Path) {
		handleNotFound(w, r)
		return
	}
	g.next.ServeHTTP(w, r)
}

type requestLogger struct {
	next   http.Handler
	logger *slog.Logger
}

// newRequestLogger returns a handler that writes one log line per request
// with method, path, status and duration.
func newRequestLogger(next http.Handler, logger *slog.Logger) http.Handler {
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

type panicRecoverer struct {
	next   http.Handler
	logger *slog.Logger
}

// newPanicRecoverer returns a handler that turns a panic in next into a
// JSON 500 and logs it. Without it, net/http drops the connection without
// sending a response.
func newPanicRecoverer(next http.Handler, logger *slog.Logger) http.Handler {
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

// Unwrap lets http.ResponseController reach the original writer, so
// features such as Flush keep working behind the middleware.
func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}
