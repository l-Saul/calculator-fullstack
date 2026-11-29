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
		{"field name written as a JSON escape", postJSON("/api/v1/add", `{"\u0061": 1, "b": 2}`), `{"operation":"add","result":3}`},
		{"whitespace around the body", postJSON("/api/v1/add", "  {\"a\": 1, \"b\": 1}\n\n"), `{"operation":"add","result":2}`},
		{"content type with charset", apiRequest{http.MethodPost, "/api/v1/add", "application/json; charset=utf-8", `{"a": 1, "b": 2}`}, `{"operation":"add","result":3}`},
		{"power", postJSON("/api/v1/power", `{"a": 2, "b": 10}`), `{"operation":"power","result":1024}`},
		{"power with negative exponent", postJSON("/api/v1/power", `{"a": 2, "b": -2}`), `{"operation":"power","result":0.25}`},
		{"power with fractional exponent", postJSON("/api/v1/power", `{"a": 9, "b": 0.5}`), `{"operation":"power","result":3}`},
		{"power with negative base", postJSON("/api/v1/power", `{"a": -2, "b": 3}`), `{"operation":"power","result":-8}`},
		{"square root", postJSON("/api/v1/sqrt", `{"a": 16}`), `{"operation":"sqrt","result":4}`},
		{"square root rounded to 15 digits", postJSON("/api/v1/sqrt", `{"a": 2}`), `{"operation":"sqrt","result":1.4142135623731}`},
		{"square root of zero", postJSON("/api/v1/sqrt", `{"a": 0}`), `{"operation":"sqrt","result":0}`},
		{"percentage", postJSON("/api/v1/percentage", `{"a": 20, "b": 150}`), `{"operation":"percentage","result":30}`},
		{"decimal percentage", postJSON("/api/v1/percentage", `{"a": 12.5, "b": 80}`), `{"operation":"percentage","result":10}`},
		{"negative percentage", postJSON("/api/v1/percentage", `{"a": -10, "b": 50}`), `{"operation":"percentage","result":-5}`},
	})
}

func TestEveryOperationHasItsOwnRoute(t *testing.T) {
	for _, operation := range calculator.Operations() {
		requestBody := `{"a": 6, "b": 3}`
		if operation.Arity() == 1 {
			requestBody = `{"a": 9}`
		}

		recorder := postJSON("/api/v1/"+operation.Name(), requestBody).send(newRouter())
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
		{"invalid UTF-8", postJSON("/api/v1/add", "{\"a\": 1, \"b\": 2, \"\xff\": 1}"), http.StatusBadRequest, "invalid_json"},
		{"comment inside the JSON", postJSON("/api/v1/add", `{"a": 1, /* note */ "b": 2}`), http.StatusBadRequest, "invalid_json"},
		{"single quotes", postJSON("/api/v1/add", `{'a': 1, 'b': 2}`), http.StatusBadRequest, "invalid_json"},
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
		{"field names in uppercase", postJSON("/api/v1/add", `{"A": 1, "B": 2}`), http.StatusBadRequest, "invalid_input"},
		{"duplicate field", postJSON("/api/v1/add", `{"a": 1, "a": 5, "b": 2}`), http.StatusBadRequest, "invalid_input"},
		{"number above the float64 range", postJSON("/api/v1/add", `{"a": 1e400, "b": 1}`), http.StatusBadRequest, "invalid_input"},
		{"power without exponent", postJSON("/api/v1/power", `{"a": 2}`), http.StatusBadRequest, "invalid_input"},
		{"percentage without base", postJSON("/api/v1/percentage", `{"a": 20}`), http.StatusBadRequest, "invalid_input"},
		{"percentage as text", postJSON("/api/v1/percentage", `{"a": "20%", "b": 150}`), http.StatusBadRequest, "invalid_input"},
		{"square root without a", postJSON("/api/v1/sqrt", `{}`), http.StatusBadRequest, "invalid_input"},
		{"square root with b", postJSON("/api/v1/sqrt", `{"a": 9, "b": 2}`), http.StatusBadRequest, "invalid_input"},
		{"square root of text", postJSON("/api/v1/sqrt", `{"a": "nine"}`), http.StatusBadRequest, "invalid_input"},
		{"square root with unknown field", postJSON("/api/v1/sqrt", `{"a": 9, "c": 1}`), http.StatusBadRequest, "invalid_input"},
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
		{"zero to a negative power", postJSON("/api/v1/power", `{"a": 0, "b": -1}`), http.StatusUnprocessableEntity, "division_by_zero"},
		{"negative base with fractional exponent", postJSON("/api/v1/power", `{"a": -8, "b": 0.5}`), http.StatusUnprocessableEntity, "not_a_real_number"},
		{"power out of range", postJSON("/api/v1/power", `{"a": 10, "b": 400}`), http.StatusUnprocessableEntity, "result_out_of_range"},
		{"square root of a negative number", postJSON("/api/v1/sqrt", `{"a": -4}`), http.StatusUnprocessableEntity, "not_a_real_number"},
		{"percentage out of range", postJSON("/api/v1/percentage", `{"a": 1e308, "b": 1e308}`), http.StatusUnprocessableEntity, "result_out_of_range"},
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
		{"GET instead of POST", get("/api/v1/add"), http.StatusMethodNotAllowed, "method_not_allowed"},
		{"GET on the square root", get("/api/v1/sqrt"), http.StatusMethodNotAllowed, "method_not_allowed"},
		{"long name for square root", postJSON("/api/v1/square-root", `{"a": 9}`), http.StatusNotFound, "not_found"},
		{"PUT instead of POST", postJSON("/api/v1/add", `{"a": 1, "b": 2}`).withMethod(http.MethodPut), http.StatusMethodNotAllowed, "method_not_allowed"},
		{"unknown operation", postJSON("/api/v1/modulo", `{"a": 1, "b": 2}`), http.StatusNotFound, "not_found"},
		{"operation names are case-sensitive", postJSON("/api/v1/ADD", `{"a": 1, "b": 2}`), http.StatusNotFound, "not_found"},
		{"trailing slash", postJSON("/api/v1/add/", `{"a": 1, "b": 2}`), http.StatusNotFound, "not_found"},
		{"double slash in the path", postJSON("/api/v1//add", `{"a": 1, "b": 2}`), http.StatusNotFound, "not_found"},
		{"dot segment in the path", postJSON("/api/v1/./add", `{"a": 1, "b": 2}`), http.StatusNotFound, "not_found"},
		{"parent segment in the path", postJSON("/api/v1/../v1/add", `{"a": 1, "b": 2}`), http.StatusNotFound, "not_found"},
		{"missing version", postJSON("/api/add", `{"a": 1, "b": 2}`), http.StatusNotFound, "not_found"},
		{"unknown version", postJSON("/api/v2/add", `{"a": 1, "b": 2}`), http.StatusNotFound, "not_found"},
		{"path outside the API", get("/"), http.StatusNotFound, "not_found"},
		{"POST on the health check", postJSON("/healthz", `{}`), http.StatusMethodNotAllowed, "method_not_allowed"},
	})
}

func TestMethodNotAllowedListsPost(t *testing.T) {
	recorder := get("/api/v1/divide").send(newRouter())

	if got := recorder.Header().Get("Allow"); got != http.MethodPost {
		t.Errorf("Allow = %q, want %q", got, http.MethodPost)
	}
}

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
