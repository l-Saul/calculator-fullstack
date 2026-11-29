package httpapi_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestHealth(t *testing.T) {
	recorder := get("/healthz").send(newRouter())

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	requireJSONContentType(t, recorder)

	var body map[string]string
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("status field = %q, want %q", body["status"], "ok")
	}
}

func TestUnknownAPIRouteReturnsJSON404(t *testing.T) {
	recorder := get("/api/v1/unknown").send(newRouter())

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
	requireJSONContentType(t, recorder)
	if body := decodeError(t, recorder); body.Error.Code != "not_found" {
		t.Errorf("error code = %q, want %q", body.Error.Code, "not_found")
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
