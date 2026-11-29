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

// maxBodyBytes is far above any valid request, which holds at most two
// numbers.
const maxBodyBytes = 1024

// operandsRequest uses pointers so a missing or null field can be told
// apart from zero.
type operandsRequest struct {
	A *float64 `json:"a"`
	B *float64 `json:"b"`
}

// decodeOperands reads the request body and returns the operands that an
// operation with the given arity needs.
func decodeOperands(w http.ResponseWriter, r *http.Request, arity int) (calculator.Operands, error) {
	body, err := readOperandsRequest(w, r)
	if err != nil {
		return calculator.Operands{}, err
	}
	return body.operands(arity)
}

// readOperandsRequest accepts only a JSON body of at most maxBodyBytes that
// holds a single object with no unknown fields.
func readOperandsRequest(w http.ResponseWriter, r *http.Request) (operandsRequest, error) {
	if !hasJSONContentType(r) {
		return operandsRequest{}, newAPIError(http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json")
	}

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()

	var body operandsRequest
	if err := decoder.Decode(&body); err != nil {
		return operandsRequest{}, translateDecodeError(err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return operandsRequest{}, invalidJSON("request body must contain a single JSON object")
	}
	return body, nil
}

// operands requires "a", requires "b" when arity is 2, and rejects a "b"
// sent to an operation that takes only "a".
func (body operandsRequest) operands(arity int) (calculator.Operands, error) {
	if body.A == nil {
		return calculator.Operands{}, missingField("a")
	}
	if arity == 1 {
		if body.B != nil {
			return calculator.Operands{}, invalidInput(`this operation takes only field "a"`)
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
func translateDecodeError(err error) error {
	var tooLarge *http.MaxBytesError
	var wrongType *json.UnmarshalTypeError

	switch {
	case errors.As(err, &tooLarge):
		return newAPIError(http.StatusRequestEntityTooLarge, "request_too_large", fmt.Sprintf("request body must not exceed %d bytes", maxBodyBytes))
	case errors.As(err, &wrongType) && wrongType.Field == "":
		return invalidJSON("request body must be a JSON object")
	case errors.As(err, &wrongType):
		return invalidInput(fmt.Sprintf("field %q must be a valid number", wrongType.Field))
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		return invalidInput("unknown field " + strings.TrimPrefix(err.Error(), "json: unknown field "))
	case errors.Is(err, io.EOF):
		return invalidJSON("request body is empty")
	default:
		return invalidJSON("request body is not valid JSON")
	}
}

func missingField(name string) error {
	return invalidInput(fmt.Sprintf("field %q is required", name))
}
