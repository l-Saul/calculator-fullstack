// Package httpapi exposes the calculator over HTTP.
package httpapi

import (
	"log/slog"
	"net/http"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

// apiPrefix is versioned, so a future breaking change can live next to
// the current routes instead of replacing them.
const apiPrefix = "/api/v1/"

// NewRouter wires every route and middleware of the service. Each
// operation gets its own route, such as /api/v1/add, and any other path
// answers with a JSON 404, so clients always receive the standard error
// format.
func NewRouter(logger *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", handleHealth)

	for _, operation := range calculator.Operations() {
		mux.Handle(apiPrefix+operation.Name(), newOperationHandler(operation))
	}
	mux.HandleFunc("/", handleNotFound)

	return withMiddleware(mux, logger)
}

// withMiddleware wraps handler with the middleware chain. The request
// logger is the outermost layer, so a request that panics is still logged
// with the 500 status written by the panic recoverer.
func withMiddleware(handler http.Handler, logger *slog.Logger) http.Handler {
	handler = newCanonicalPathGuard(handler)
	handler = newPanicRecoverer(handler, logger)
	return newRequestLogger(handler, logger)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodGet) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func handleNotFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotFound, "not_found", "route not found")
}
