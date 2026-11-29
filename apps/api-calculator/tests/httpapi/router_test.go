package httpapi_test

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestHealth(t *testing.T) {
	recorder := apiRequest{http.MethodGet, "/healthz", "", ""}.send(newRouter())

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
	recorder := apiRequest{http.MethodGet, "/api/v1/unknown", "", ""}.send(newRouter())

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
	requireJSONContentType(t, recorder)
	if body := decodeError(t, recorder); body.Error.Code != "not_found" {
		t.Errorf("error code = %q, want %q", body.Error.Code, "not_found")
	}
}
