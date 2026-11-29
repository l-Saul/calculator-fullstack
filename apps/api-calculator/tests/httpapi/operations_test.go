package httpapi_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

type successCase struct {
	name     string
	request  apiRequest
	wantBody string
}

// run compares the raw body, so details like "-0" instead of "0" are caught.
func (tc successCase) run(t *testing.T) {
	recorder := tc.request.send(newRouter())

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}
	requireJSONContentType(t, recorder)
	if got := strings.TrimSpace(recorder.Body.String()); got != tc.wantBody {
		t.Errorf("body = %s, want %s", got, tc.wantBody)
	}
}

type errorCase struct {
	name       string
	request    apiRequest
	wantStatus int
	wantCode   string
}

func (tc errorCase) run(t *testing.T) {
	recorder := tc.request.send(newRouter())

	if recorder.Code != tc.wantStatus {
		t.Fatalf("status = %d, want %d, body %s", recorder.Code, tc.wantStatus, recorder.Body.String())
	}
	requireJSONContentType(t, recorder)

	body := decodeError(t, recorder)
	if body.Error.Code != tc.wantCode {
		t.Errorf("error code = %q, want %q", body.Error.Code, tc.wantCode)
	}
	if body.Error.Message == "" {
		t.Error("error message is empty")
	}
}

func runSuccessCases(t *testing.T, cases []successCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func runErrorCases(t *testing.T, cases []errorCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestOperationsReturnTheResult(t *testing.T) {
	runSuccessCases(t, []successCase{
		{"add", postJSON("/api/v1/add", `{"a": 2, "b": 3}`), `{"operation":"add","result":5}`},
		{"add negatives", postJSON("/api/v1/add", `{"a": -7, "b": -3}`), `{"operation":"add","result":-10}`},
		{"add decimals without binary noise", postJSON("/api/v1/add", `{"a": 0.1, "b": 0.2}`), `{"operation":"add","result":0.3}`},
		{"subtract", postJSON("/api/v1/subtract", `{"a": 3, "b": 5}`), `{"operation":"subtract","result":-2}`},
		{"multiply", postJSON("/api/v1/multiply", `{"a": 1.1, "b": 1.1}`), `{"operation":"multiply","result":1.21}`},
		{"multiply with exponent notation", postJSON("/api/v1/multiply", `{"a": 1e3, "b": 2}`), `{"operation":"multiply","result":2000}`},
		{"multiply never answers negative zero", postJSON("/api/v1/multiply", `{"a": 0, "b": -5}`), `{"operation":"multiply","result":0}`},
		{"divide", postJSON("/api/v1/divide", `{"a": 10, "b": 4}`), `{"operation":"divide","result":2.5}`},
		{"divide with repeating decimal", postJSON("/api/v1/divide", `{"a": 1, "b": 3}`), `{"operation":"divide","result":0.333333333333333}`},
		{"fields in any order", postJSON("/api/v1/subtract", `{"b": 1, "a": 10}`), `{"operation":"subtract","result":9}`},
		{"whitespace around the body", postJSON("/api/v1/add", "  {\"a\": 1, \"b\": 1}\n\n"), `{"operation":"add","result":2}`},
		{"content type with charset", apiRequest{http.MethodPost, "/api/v1/add", "application/json; charset=utf-8", `{"a": 1, "b": 2}`}, `{"operation":"add","result":3}`},
	})
}

func TestEveryOperationHasItsOwnRoute(t *testing.T) {
	for _, operation := range calculator.Operations() {
		recorder := postJSON("/api/v1/"+operation.Name(), `{"a": 6, "b": 3}`).send(newRouter())
		if recorder.Code != http.StatusOK {
			t.Errorf("POST /api/v1/%s status = %d, want %d", operation.Name(), recorder.Code, http.StatusOK)
			continue
		}

		var body struct {
			Operation string `json:"operation"`
		}
		if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body.Operation != operation.Name() {
			t.Errorf("POST /api/v1/%s answered operation %q", operation.Name(), body.Operation)
		}
	}
}

func TestOperationsRejectMalformedBodies(t *testing.T) {
	tooLarge := `{"a": 1, "b": 2` + strings.Repeat(" ", 2048) + `}`

	runErrorCases(t, []errorCase{
		{"empty body", postJSON("/api/v1/add", ""), http.StatusBadRequest, "invalid_json"},
		{"truncated JSON", postJSON("/api/v1/add", `{"a": 1,`), http.StatusBadRequest, "invalid_json"},
		{"array instead of object", postJSON("/api/v1/add", `[1, 2]`), http.StatusBadRequest, "invalid_json"},
		{"string instead of object", postJSON("/api/v1/add", `"1 + 2"`), http.StatusBadRequest, "invalid_json"},
		{"two objects in one body", postJSON("/api/v1/add", `{"a": 1, "b": 2} {"a": 3, "b": 4}`), http.StatusBadRequest, "invalid_json"},
		{"NaN literal", postJSON("/api/v1/add", `{"a": NaN, "b": 1}`), http.StatusBadRequest, "invalid_json"},
		{"Infinity literal", postJSON("/api/v1/add", `{"a": Infinity, "b": 1}`), http.StatusBadRequest, "invalid_json"},
		{"hexadecimal number", postJSON("/api/v1/add", `{"a": 0x10, "b": 1}`), http.StatusBadRequest, "invalid_json"},
		{"number with leading plus", postJSON("/api/v1/add", `{"a": +1, "b": 1}`), http.StatusBadRequest, "invalid_json"},
		{"body over the size limit", postJSON("/api/v1/add", tooLarge), http.StatusRequestEntityTooLarge, "request_too_large"},
	})
}

func TestOperationsRejectInvalidOperands(t *testing.T) {
	runErrorCases(t, []errorCase{
		{"missing a", postJSON("/api/v1/add", `{"b": 2}`), http.StatusBadRequest, "invalid_input"},
		{"missing b", postJSON("/api/v1/subtract", `{"a": 2}`), http.StatusBadRequest, "invalid_input"},
		{"empty object", postJSON("/api/v1/multiply", `{}`), http.StatusBadRequest, "invalid_input"},
		{"null operand", postJSON("/api/v1/divide", `{"a": null, "b": 2}`), http.StatusBadRequest, "invalid_input"},
		{"number as string", postJSON("/api/v1/add", `{"a": "2", "b": 3}`), http.StatusBadRequest, "invalid_input"},
		{"boolean operand", postJSON("/api/v1/add", `{"a": true, "b": 3}`), http.StatusBadRequest, "invalid_input"},
		{"array operand", postJSON("/api/v1/add", `{"a": [1], "b": 3}`), http.StatusBadRequest, "invalid_input"},
		{"object operand", postJSON("/api/v1/add", `{"a": {"value": 1}, "b": 3}`), http.StatusBadRequest, "invalid_input"},
		{"unknown field", postJSON("/api/v1/add", `{"a": 1, "b": 2, "c": 3}`), http.StatusBadRequest, "invalid_input"},
		{"number above the float64 range", postJSON("/api/v1/add", `{"a": 1e400, "b": 1}`), http.StatusBadRequest, "invalid_input"},
	})
}

func TestOperationsRejectImpossibleCalculations(t *testing.T) {
	runErrorCases(t, []errorCase{
		{"division by zero", postJSON("/api/v1/divide", `{"a": 1, "b": 0}`), http.StatusUnprocessableEntity, "division_by_zero"},
		{"division by negative zero", postJSON("/api/v1/divide", `{"a": 1, "b": -0}`), http.StatusUnprocessableEntity, "division_by_zero"},
		{"zero divided by zero", postJSON("/api/v1/divide", `{"a": 0, "b": 0.0}`), http.StatusUnprocessableEntity, "division_by_zero"},
		{"sum out of range", postJSON("/api/v1/add", `{"a": 1.7e308, "b": 1.7e308}`), http.StatusUnprocessableEntity, "result_out_of_range"},
		{"difference out of range", postJSON("/api/v1/subtract", `{"a": -1.7e308, "b": 1.7e308}`), http.StatusUnprocessableEntity, "result_out_of_range"},
		{"product out of range", postJSON("/api/v1/multiply", `{"a": 1e308, "b": 10}`), http.StatusUnprocessableEntity, "result_out_of_range"},
		{"quotient out of range", postJSON("/api/v1/divide", `{"a": 1e308, "b": 0.1}`), http.StatusUnprocessableEntity, "result_out_of_range"},
	})
}

func TestOperationsRejectWrongContentType(t *testing.T) {
	runErrorCases(t, []errorCase{
		{"no content type", apiRequest{http.MethodPost, "/api/v1/add", "", `{"a": 1, "b": 2}`}, http.StatusUnsupportedMediaType, "unsupported_media_type"},
		{"plain text", apiRequest{http.MethodPost, "/api/v1/add", "text/plain", `{"a": 1, "b": 2}`}, http.StatusUnsupportedMediaType, "unsupported_media_type"},
		{"form data", apiRequest{http.MethodPost, "/api/v1/add", "application/x-www-form-urlencoded", "a=1&b=2"}, http.StatusUnsupportedMediaType, "unsupported_media_type"},
	})
}

func TestOperationsRejectWrongRoutesAndMethods(t *testing.T) {
	runErrorCases(t, []errorCase{
		{"GET instead of POST", apiRequest{http.MethodGet, "/api/v1/add", "", ""}, http.StatusMethodNotAllowed, "method_not_allowed"},
		{"PUT instead of POST", postJSON("/api/v1/add", `{"a": 1, "b": 2}`).withMethod(http.MethodPut), http.StatusMethodNotAllowed, "method_not_allowed"},
		{"unknown operation", postJSON("/api/v1/modulo", `{"a": 1, "b": 2}`), http.StatusNotFound, "not_found"},
		{"operation names are case-sensitive", postJSON("/api/v1/ADD", `{"a": 1, "b": 2}`), http.StatusNotFound, "not_found"},
		{"trailing slash", postJSON("/api/v1/add/", `{"a": 1, "b": 2}`), http.StatusNotFound, "not_found"},
		{"missing version", postJSON("/api/add", `{"a": 1, "b": 2}`), http.StatusNotFound, "not_found"},
		{"unknown version", postJSON("/api/v2/add", `{"a": 1, "b": 2}`), http.StatusNotFound, "not_found"},
		{"path outside the API", apiRequest{http.MethodGet, "/", "", ""}, http.StatusNotFound, "not_found"},
		{"POST on the health check", postJSON("/healthz", `{}`), http.StatusMethodNotAllowed, "method_not_allowed"},
	})
}

func TestMethodNotAllowedListsPost(t *testing.T) {
	recorder := apiRequest{http.MethodGet, "/api/v1/divide", "", ""}.send(newRouter())

	if got := recorder.Header().Get("Allow"); got != http.MethodPost {
		t.Errorf("Allow = %q, want %q", got, http.MethodPost)
	}
}
