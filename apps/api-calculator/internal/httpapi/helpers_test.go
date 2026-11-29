package httpapi_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/httpapi"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func newRouter() http.Handler {
	return httpapi.NewRouter(discardLogger())
}

// apiRequest describes one HTTP call. An empty contentType sends the
// request without that header.
type apiRequest struct {
	method      string
	path        string
	contentType string
	body        string
}

func get(path string) apiRequest {
	return apiRequest{method: http.MethodGet, path: path}
}

func postJSON(path, body string) apiRequest {
	return apiRequest{method: http.MethodPost, path: path, contentType: "application/json", body: body}
}

func (r apiRequest) withMethod(method string) apiRequest {
	r.method = method
	return r
}

func (r apiRequest) send(handler http.Handler) *httptest.ResponseRecorder {
	request := httptest.NewRequest(r.method, r.path, strings.NewReader(r.body))
	if r.contentType != "" {
		request.Header.Set("Content-Type", r.contentType)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

// errorBody mirrors the error format clients rely on. It is declared here
// instead of reusing the server type, so a change to that format breaks
// the tests.
type errorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func decodeError(t *testing.T, recorder *httptest.ResponseRecorder) errorBody {
	t.Helper()

	var body errorBody
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode error body: %v", err)
	}
	return body
}

func requireJSONContentType(t *testing.T, recorder *httptest.ResponseRecorder) {
	t.Helper()

	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
}
