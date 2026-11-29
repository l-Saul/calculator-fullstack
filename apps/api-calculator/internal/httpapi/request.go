package httpapi

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"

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
// holds a single object. encoding/json/v2 matches field names exactly and
// rejects duplicate names, invalid UTF-8 and data after the object, and
// RejectUnknownMembers adds fields other than "a" and "b" to that list.
func readOperandsRequest(w http.ResponseWriter, r *http.Request) (operandsRequest, error) {
	if !hasJSONContentType(r) {
		return operandsRequest{}, newAPIError(http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json")
	}

	var body operandsRequest
	reader := http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := json.UnmarshalRead(reader, &body, json.RejectUnknownMembers(true)); err != nil {
		return operandsRequest{}, translateDecodeError(err)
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

// translateDecodeError turns a decoding failure into an apiError. A
// semantic error with an empty JSON pointer means the body itself is not an
// object, while a pointer such as "/a" names the field with a wrong value.
func translateDecodeError(err error) error {
	var tooLarge *http.MaxBytesError
	var semantic *json.SemanticError

	switch {
	case errors.As(err, &tooLarge):
		return newAPIError(http.StatusRequestEntityTooLarge, "request_too_large", fmt.Sprintf("request body must not exceed %d bytes", maxBodyBytes))
	case errors.Is(err, json.ErrUnknownName):
		return invalidInput(fmt.Sprintf("unknown field %q", fieldName(err)))
	case errors.Is(err, jsontext.ErrDuplicateName):
		return invalidInput(fmt.Sprintf("field %q appears more than once", fieldName(err)))
	case errors.As(err, &semantic) && semantic.JSONPointer == "":
		return invalidJSON("request body must be a JSON object")
	case errors.As(err, &semantic):
		return invalidInput(fmt.Sprintf("field %q must be a valid number", fieldName(err)))
	case errors.Is(err, io.ErrUnexpectedEOF):
		return invalidJSON("request body is empty or incomplete")
	default:
		return invalidJSON("request body is not valid JSON")
	}
}

// fieldName reads the field a decoding error points to, such as "a" for
// the JSON pointer "/a".
func fieldName(err error) string {
	var semantic *json.SemanticError
	if errors.As(err, &semantic) {
		return semantic.JSONPointer.LastToken()
	}
	var syntactic *jsontext.SyntacticError
	if errors.As(err, &syntactic) {
		return syntactic.JSONPointer.LastToken()
	}
	return ""
}

func missingField(name string) error {
	return invalidInput(fmt.Sprintf("field %q is required", name))
}
