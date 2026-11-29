package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
)

// errorResponse is the body of every API error. Code is stable and meant
// for program logic. Message is meant for people.
type errorResponse struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// apiError is an error that already carries its HTTP status and code.
// Functions return it like any other error, and writeFailure sends it.
type apiError struct {
	status  int
	code    string
	message string
}

func newAPIError(status int, code, message string) *apiError {
	return &apiError{status: status, code: code, message: message}
}

func (e *apiError) Error() string {
	return e.message
}

func invalidJSON(message string) error {
	return newAPIError(http.StatusBadRequest, "invalid_json", message)
}

func invalidInput(message string) error {
	return newAPIError(http.StatusBadRequest, "invalid_input", message)
}

// writeFailure sends err in the standard error format. An apiError keeps
// its own status, and any other error goes through
// translateCalculationError.
func writeFailure(w http.ResponseWriter, err error) {
	var failure *apiError
	if !errors.As(err, &failure) {
		failure = translateCalculationError(err)
	}
	writeError(w, failure.status, failure.code, failure.Error())
}

// writeJSON marks the body as nosniff, so browsers never treat it as
// anything other than JSON. Encoding errors are ignored because the status
// line is already sent and the response can no longer change.
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorResponse{Error: errorBody{Code: code, Message: message}})
}

// allowMethod answers 405 with an Allow header when r does not use method.
func allowMethod(w http.ResponseWriter, r *http.Request, method string) bool {
	if r.Method == method {
		return true
	}
	w.Header().Set("Allow", method)
	writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "only "+method+" is allowed")
	return false
}
