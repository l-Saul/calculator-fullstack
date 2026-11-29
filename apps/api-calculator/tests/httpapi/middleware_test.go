package httpapi_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/httpapi"
)

type panickingHandler struct{}

func (panickingHandler) ServeHTTP(http.ResponseWriter, *http.Request) {
	panic("unexpected bug")
}

type teapotHandler struct{}

func (teapotHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusTeapot)
}

func TestPanicRecovererReturnsJSON500(t *testing.T) {
	handler := httpapi.NewPanicRecoverer(panickingHandler{}, discardLogger())

	recorder := apiRequest{http.MethodGet, "/api/v1/anything", "", ""}.send(handler)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
	if body := decodeError(t, recorder); body.Error.Code != "internal_error" {
		t.Errorf("error code = %q, want %q", body.Error.Code, "internal_error")
	}
}

func TestRequestLoggerRecordsStatus(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&output, nil))
	handler := httpapi.NewRequestLogger(teapotHandler{}, logger)

	apiRequest{http.MethodGet, "/healthz", "", ""}.send(handler)

	line := output.String()
	for _, want := range []string{"method=GET", "path=/healthz", "status=418"} {
		if !strings.Contains(line, want) {
			t.Errorf("log line %q does not contain %q", line, want)
		}
	}
}
