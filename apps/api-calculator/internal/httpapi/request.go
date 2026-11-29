package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
)

// maxBodyBytes is far above any valid request, which holds two numbers.
const maxBodyBytes = 1024

// operandsRequest uses pointers so a missing or null field can be told
// apart from zero.
type operandsRequest struct {
	A *float64 `json:"a"`
	B *float64 `json:"b"`
}

// decodeOperands reads a JSON object with exactly the numeric fields "a"
// and "b". It rejects other content types, bodies over maxBodyBytes,
// unknown fields, trailing data, and values that are missing, null or not
// numbers.
func decodeOperands(w http.ResponseWriter, r *http.Request) (a, b float64, failure *apiError) {
	if !hasJSONContentType(r) {
		return 0, 0, &apiError{http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json"}
	}

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()

	var body operandsRequest
	if err := decoder.Decode(&body); err != nil {
		return 0, 0, translateDecodeError(err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return 0, 0, &apiError{http.StatusBadRequest, "invalid_json", "request body must contain a single JSON object"}
	}

	if body.A == nil {
		return 0, 0, missingField("a")
	}
	if body.B == nil {
		return 0, 0, missingField("b")
	}
	return *body.A, *body.B, nil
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
