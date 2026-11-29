package httpapi

import (
	"errors"
	"net/http"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

// calculationErrors lists the domain errors a client can cause with valid
// numbers. They return 422, which separates a well-formed request with an
// impossible calculation from a malformed request (400). Any other error
// is a bug and returns 500 without exposing internal details.
var calculationErrors = []struct {
	err  error
	code string
}{
	{calculator.ErrDivisionByZero, "division_by_zero"},
	{calculator.ErrNotRealNumber, "not_a_real_number"},
	{calculator.ErrResultOutOfRange, "result_out_of_range"},
}

type operationResponse struct {
	Operation string  `json:"operation"`
	Result    float64 `json:"result"`
}

// operationHandler serves one calculator operation at its own route. It
// accepts only POST with a JSON body holding "a", plus "b" for operations
// that take two numbers.
type operationHandler struct {
	operation calculator.Operation
}

func newOperationHandler(operation calculator.Operation) *operationHandler {
	return &operationHandler{operation: operation}
}

func (h *operationHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !allowMethod(w, r, http.MethodPost) {
		return
	}

	operands, err := decodeOperands(w, r, h.operation.Arity())
	if err != nil {
		writeFailure(w, err)
		return
	}

	result, err := calculator.Calculate(h.operation, operands)
	if err != nil {
		writeFailure(w, err)
		return
	}

	writeJSON(w, http.StatusOK, operationResponse{Operation: h.operation.Name(), Result: result})
}

func translateCalculationError(err error) *apiError {
	for _, known := range calculationErrors {
		if errors.Is(err, known.err) {
			return newAPIError(http.StatusUnprocessableEntity, known.code, err.Error())
		}
	}
	return newAPIError(http.StatusInternalServerError, "internal_error", "unexpected error")
}
