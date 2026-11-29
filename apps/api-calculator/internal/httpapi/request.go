package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

// maxBodyBytes is far above any valid request, which holds two numbers.
const maxBodyBytes = 1024

// operandsRequest uses pointers so a missing or null field can be told
// apart from zero.
type operandsRequest struct {
	A *float64 `json:"a"`
	B *float64 `json:"b"`
}

// decodeOperands reads a JSON object with the numeric field "a", plus "b"
// when arity is 2. It rejects other content types, bodies over
// maxBodyBytes, unknown fields, trailing data, values that are missing,
// null or not numbers, and a "b" sent to an operation that takes only "a".
func decodeOperands(w http.ResponseWriter, r *http.Request, arity int) (calculator.Operands, *apiError) {
	if !hasJSONContentType(r) {
		return calculator.Operands{}, &apiError{http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json"}
	}

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()

	var body operandsRequest
	if err := decoder.Decode(&body); err != nil {
		return calculator.Operands{}, translateDecodeError(err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return calculator.Operands{}, &apiError{http.StatusBadRequest, "invalid_json", "request body must contain a single JSON object"}
	}

	if body.A == nil {
		return calculator.Operands{}, missingField("a")
	}
	if arity == 1 {
		if body.B != nil {
			return calculator.Operands{}, &apiError{http.StatusBadRequest, "invalid_input", `this operation takes only field "a"`}
		}
		return calculator.Operands{A: *body.A}, nil
	}
	if body.B == nil {
		return calculator.Operands{}, missingField("b")
	}
	return calculator.Operands{A: *body.A, B: *body.B}, nil
}

func hasJSONContentType(r *http.Request) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	return err == nil && mediaType == "application/json"
}

// translateDecodeError matches unknown fields by message because
// encoding/json reports them with a plain error that has no type.
func translateDecodeError(err error) *apiError {
	var tooLarge *http.MaxBytesError
	var wrongType *json.UnmarshalTypeError

	switch {
	case errors.As(err, &tooLarge):
		return &apiError{http.StatusRequestEntityTooLarge, "request_too_large", fmt.Sprintf("request body must not exceed %d bytes", maxBodyBytes)}
	case errors.As(err, &wrongType) && wrongType.Field == "":
		return &apiError{http.StatusBadRequest, "invalid_json", "request body must be a JSON object"}
	case errors.As(err, &wrongType):
		return &apiError{http.StatusBadRequest, "invalid_input", fmt.Sprintf("field %q must be a valid number", wrongType.Field)}
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		return &apiError{http.StatusBadRequest, "invalid_input", "unknown field " + strings.TrimPrefix(err.Error(), "json: unknown field ")}
	case errors.Is(err, io.EOF):
		return &apiError{http.StatusBadRequest, "invalid_json", "request body is empty"}
	default:
		return &apiError{http.StatusBadRequest, "invalid_json", "request body is not valid JSON"}
	}
}

func missingField(name string) *apiError {
	return &apiError{http.StatusBadRequest, "invalid_input", fmt.Sprintf("field %q is required", name)}
}
