package httpapi_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	recorder := get("/healthz").send(newRouter())

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	requireJSONContentType(t, recorder)
	if got := strings.TrimSpace(recorder.Body.String()); got != `{"status":"ok"}` {
		t.Errorf("body = %s, want %s", got, `{"status":"ok"}`)
	}
}

func TestResponsesDisableContentSniffing(t *testing.T) {
	responses := map[string]apiRequest{
		"success": postJSON("/api/v1/add", `{"a": 1, "b": 2}`),
		"error":   postJSON("/api/v1/divide", `{"a": 1, "b": 0}`),
		"health":  get("/healthz"),
	}

	for name, request := range responses {
		recorder := request.send(newRouter())
		if got := recorder.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("%s: X-Content-Type-Options = %q, want %q", name, got, "nosniff")
		}
	}
}
