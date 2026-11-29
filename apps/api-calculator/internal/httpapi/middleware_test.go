package httpapi

import (
	"bytes"
	"log/slog"
	"net/http"
	"strings"
	"testing"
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
	handler := newPanicRecoverer(panickingHandler{}, discardLogger())

	recorder := serve(handler, http.MethodGet, "/api/v1/anything")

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
	handler := newRequestLogger(teapotHandler{}, logger)

	serve(handler, http.MethodGet, "/healthz")

	line := output.String()
	for _, want := range []string{"method=GET", "path=/healthz", "status=418"} {
		if !strings.Contains(line, want) {
			t.Errorf("log line %q does not contain %q", line, want)
		}
	}
}
