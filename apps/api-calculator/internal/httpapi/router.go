// Package httpapi exposes the calculator over HTTP.
package httpapi

import (
	"log/slog"
	"net/http"
)

// NewRouter wires every route and middleware of the service.
//
// Unknown /api paths answer with a JSON 404 instead of falling through to
// the frontend. When staticDir is set, the built frontend is served from
// "/". The request logger wraps the panic recoverer, so a request that
// panics is still logged with status 500.
func NewRouter(logger *slog.Logger, staticDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealth)
	mux.HandleFunc("/api/", handleNotFound)

	if staticDir != "" {
		mux.Handle("/", http.FileServer(http.Dir(staticDir)))
	}

	var handler http.Handler = mux
	handler = newPanicRecoverer(handler, logger)
	handler = newRequestLogger(handler, logger)

	return handler
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func handleNotFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotFound, "not_found", "route not found")
}
