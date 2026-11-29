package httpapi_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

// The arithmetic itself is tested in package calculator. These tests cover
// the HTTP contract: routes, request parsing, response format and the
// status and code of every error.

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

func TestEveryRouteReturnsItsResult(t *testing.T) {
	runSuccessCases(t, []successCase{
		{"add", postJSON("/api/v1/add", `{"a": 2, "b": 3}`), `{"operation":"add","result":5}`},
		{"subtract", postJSON("/api/v1/subtract", `{"a": 3, "b": 5}`), `{"operation":"subtract","result":-2}`},
		{"multiply", postJSON("/api/v1/multiply", `{"a": 4, "b": 2.5}`), `{"operation":"multiply","result":10}`},
		{"divide", postJSON("/api/v1/divide", `{"a": 10, "b": 4}`), `{"operation":"divide","result":2.5}`},
		{"power", postJSON("/api/v1/power", `{"a": 2, "b": 10}`), `{"operation":"power","result":1024}`},
		{"sqrt", postJSON("/api/v1/sqrt", `{"a": 16}`), `{"operation":"sqrt","result":4}`},
		{"percentage", postJSON("/api/v1/percentage", `{"a": 20, "b": 150}`), `{"operation":"percentage","result":30}`},
	})
}

func TestRequestAndResponseFormat(t *testing.T) {
	runSuccessCases(t, []successCase{
		{"result shows the rounded value", postJSON("/api/v1/add", `{"a": 0.1, "b": 0.2}`), `{"operation":"add","result":0.3}`},
		{"result is never -0", postJSON("/api/v1/multiply", `{"a": 0, "b": -5}`), `{"operation":"multiply","result":0}`},
		{"numbers in exponent notation", postJSON("/api/v1/multiply", `{"a": 1e3, "b": 2}`), `{"operation":"multiply","result":2000}`},
		{"whitespace around the object", postJSON("/api/v1/add", "  {\"a\": 1, \"b\": 1}\n\n"), `{"operation":"add","result":2}`},
		{"field name written as a JSON escape", postJSON("/api/v1/add", `{"a": 1, "b": 2}`), `{"operation":"add","result":3}`},
		{"content type with charset", apiRequest{http.MethodPost, "/api/v1/add", "application/json; charset=utf-8", `{"a": 1, "b": 2}`}, `{"operation":"add","result":3}`},
	})
}

func TestMalformedBodiesAreRejected(t *testing.T) {
	tooLarge := `{"a": 1, "b": 2` + strings.Repeat(" ", 2048) + `}`

	runErrorCases(t, []errorCase{
		{"empty body", postJSON("/api/v1/add", ""), http.StatusBadRequest, "invalid_json"},
		{"truncated JSON", postJSON("/api/v1/add", `{"a": 1,`), http.StatusBadRequest, "invalid_json"},
		{"array instead of object", postJSON("/api/v1/add", `[1, 2]`), http.StatusBadRequest, "invalid_json"},
		{"two objects in one body", postJSON("/api/v1/add", `{"a": 1, "b": 2} {"a": 3, "b": 4}`), http.StatusBadRequest, "invalid_json"},
		{"NaN is not a JSON number", postJSON("/api/v1/add", `{"a": NaN, "b": 1}`), http.StatusBadRequest, "invalid_json"},
		{"body over the size limit", postJSON("/api/v1/add", tooLarge), http.StatusRequestEntityTooLarge, "request_too_large"},
	})
}

func TestInvalidOperandsAreRejected(t *testing.T) {
	runErrorCases(t, []errorCase{
		{"missing a", postJSON("/api/v1/add", `{"b": 2}`), http.StatusBadRequest, "invalid_input"},
		{"missing b", postJSON("/api/v1/subtract", `{"a": 2}`), http.StatusBadRequest, "invalid_input"},
		{"null counts as missing", postJSON("/api/v1/divide", `{"a": null, "b": 2}`), http.StatusBadRequest, "invalid_input"},
		{"number sent as text", postJSON("/api/v1/add", `{"a": "2", "b": 3}`), http.StatusBadRequest, "invalid_input"},
		{"number above the float64 range", postJSON("/api/v1/add", `{"a": 1e400, "b": 1}`), http.StatusBadRequest, "invalid_input"},
		{"unknown field", postJSON("/api/v1/add", `{"a": 1, "b": 2, "c": 3}`), http.StatusBadRequest, "invalid_input"},
		{"field names are case-sensitive", postJSON("/api/v1/add", `{"A": 1, "B": 2}`), http.StatusBadRequest, "invalid_input"},
		{"duplicate field", postJSON("/api/v1/add", `{"a": 1, "a": 5, "b": 2}`), http.StatusBadRequest, "invalid_input"},
		{"square root without a", postJSON("/api/v1/sqrt", `{}`), http.StatusBadRequest, "invalid_input"},
		{"square root with b", postJSON("/api/v1/sqrt", `{"a": 9, "b": 2}`), http.StatusBadRequest, "invalid_input"},
	})
}

func TestEveryCalculationErrorHasItsCode(t *testing.T) {
	runErrorCases(t, []errorCase{
		{"division by zero", postJSON("/api/v1/divide", `{"a": 1, "b": 0}`), http.StatusUnprocessableEntity, "division_by_zero"},
		{"not a real number", postJSON("/api/v1/sqrt", `{"a": -4}`), http.StatusUnprocessableEntity, "not_a_real_number"},
		{"result out of range", postJSON("/api/v1/multiply", `{"a": 1e308, "b": 10}`), http.StatusUnprocessableEntity, "result_out_of_range"},
	})
}

func TestWrongContentTypeIsRejected(t *testing.T) {
	runErrorCases(t, []errorCase{
		{"no content type", apiRequest{http.MethodPost, "/api/v1/add", "", `{"a": 1, "b": 2}`}, http.StatusUnsupportedMediaType, "unsupported_media_type"},
		{"plain text", apiRequest{http.MethodPost, "/api/v1/add", "text/plain", `{"a": 1, "b": 2}`}, http.StatusUnsupportedMediaType, "unsupported_media_type"},
	})
}

func TestWrongRoutesAndMethodsAreRejected(t *testing.T) {
	runErrorCases(t, []errorCase{
		{"GET instead of POST", get("/api/v1/add"), http.StatusMethodNotAllowed, "method_not_allowed"},
		{"POST on the health check", postJSON("/healthz", `{}`), http.StatusMethodNotAllowed, "method_not_allowed"},
		{"unknown operation", postJSON("/api/v1/modulo", `{"a": 1, "b": 2}`), http.StatusNotFound, "not_found"},
		{"unknown version", postJSON("/api/v2/add", `{"a": 1, "b": 2}`), http.StatusNotFound, "not_found"},
		{"path outside the API", get("/"), http.StatusNotFound, "not_found"},
		{"trailing slash", postJSON("/api/v1/add/", `{"a": 1, "b": 2}`), http.StatusNotFound, "not_found"},
		{"double slash", postJSON("/api/v1//add", `{"a": 1, "b": 2}`), http.StatusNotFound, "not_found"},
		{"parent segment", postJSON("/api/v1/../v1/add", `{"a": 1, "b": 2}`), http.StatusNotFound, "not_found"},
	})
}

func TestMethodNotAllowedListsPost(t *testing.T) {
	recorder := get("/api/v1/divide").send(newRouter())

	if got := recorder.Header().Get("Allow"); got != http.MethodPost {
		t.Errorf("Allow = %q, want %q", got, http.MethodPost)
	}
}

// The frontend shows these messages, so each one must name the field the
// client has to fix.
func TestErrorMessagesNameTheField(t *testing.T) {
	cases := map[string]string{
		`{"A": 1, "b": 2}`:         `unknown field "A"`,
		`{"a": 1, "a": 5, "b": 2}`: `field "a" appears more than once`,
		`{"a": "2", "b": 3}`:       `field "a" must be a valid number`,
		`{"a": 1}`:                 `field "b" is required`,
	}

	for body, want := range cases {
		recorder := postJSON("/api/v1/add", body).send(newRouter())
		if got := decodeError(t, recorder).Error.Message; got != want {
			t.Errorf("body %s: message = %q, want %q", body, got, want)
		}
	}
}

// FuzzOperationRequests sends generated bodies to every operation. Whatever
// the input, the answer must be valid JSON with an expected status, and
// never a 500. Run it with: go test -fuzz=FuzzOperationRequests ./internal/httpapi
func FuzzOperationRequests(f *testing.F) {
	seeds := []string{
		`{"a": 1, "b": 2}`, `{"a": 9}`, ``, `{`, `[1, 2]`, `null`, `{"a": "x", "b": 1}`,
		`{"a": 1e400, "b": 1}`, `{"a": 1, "a": 2, "b": 3}`, `{"A": 1, "B": 2}`, `{"a": -8, "b": 0.5}`,
	}
	for _, seed := range seeds {
		for index := range calculator.Operations() {
			f.Add(uint8(index), seed)
		}
	}
	f.Fuzz(checkOperationRequest)
}

var expectedOperationStatuses = map[int]bool{
	http.StatusOK:                    true,
	http.StatusBadRequest:            true,
	http.StatusRequestEntityTooLarge: true,
	http.StatusUnprocessableEntity:   true,
}

func checkOperationRequest(t *testing.T, operationIndex uint8, body string) {
	operations := calculator.Operations()
	operation := operations[int(operationIndex)%len(operations)]

	recorder := postJSON("/api/v1/"+operation.Name(), body).send(newRouter())

	if !expectedOperationStatuses[recorder.Code] {
		t.Fatalf("POST /api/v1/%s with body %q: status = %d, body %s", operation.Name(), body, recorder.Code, recorder.Body.String())
	}
	requireJSONContentType(t, recorder)
	if !json.Valid(recorder.Body.Bytes()) {
		t.Fatalf("POST /api/v1/%s with body %q: response is not valid JSON: %s", operation.Name(), body, recorder.Body.String())
	}
}
