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

// flushingHandler answers 500 when http.ResponseController cannot reach
// the original writer.
type flushingHandler struct{}

func (flushingHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	if err := http.NewResponseController(w).Flush(); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
	}
}

type teapotHandler struct{}

func (teapotHandler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusTeapot)
}

// A bug that panics must still give the client a JSON 500 and leave a log
// line with that status, which depends on the order of the middleware.
func TestPanicIsAnsweredAndLoggedAs500(t *testing.T) {
	var logs bytes.Buffer
	handler := httpapi.WithMiddleware(panickingHandler{}, slog.New(slog.NewTextHandler(&logs, nil)))

	recorder := get("/api/v1/add").send(handler)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
	if body := decodeError(t, recorder); body.Error.Code != "internal_error" {
		t.Errorf("error code = %q, want %q", body.Error.Code, "internal_error")
	}
	for _, want := range []string{"panic recovered", "status=500"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("logs do not contain %q:\n%s", want, logs.String())
		}
	}
}

func TestRequestLoggerRecordsMethodPathAndStatus(t *testing.T) {
	var logs bytes.Buffer
	handler := httpapi.NewRequestLogger(teapotHandler{}, slog.New(slog.NewTextHandler(&logs, nil)))

	get("/healthz").send(handler)

	for _, want := range []string{"method=GET", "path=/healthz", "status=418"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("log line %q does not contain %q", logs.String(), want)
		}
	}
}

func TestRequestLoggerKeepsResponseControllerWorking(t *testing.T) {
	handler := httpapi.NewRequestLogger(flushingHandler{}, discardLogger())

	recorder := get("/anything").send(handler)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, so Flush did not reach the original writer", recorder.Code, http.StatusOK)
	}
	if !recorder.Flushed {
		t.Error("response was not flushed")
	}
}
