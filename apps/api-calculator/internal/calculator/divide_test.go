package calculator_test

import (
	"math"
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

func TestDivide(t *testing.T) {
	divide := calculator.Divide{}
	runCalculationCases(t, []calculationCase{
		{"exact quotient", divide, 10, 4, 2.5},
		{"negative by positive", divide, -9, 3, -3},
		{"negative by negative", divide, -9, -3, 3},
		{"result below one", divide, 1, 8, 0.125},
	})
}

// Zero divided by zero is also a division by zero, not NaN, so the client
// gets one clear reason for every zero divisor.
func TestDivideByZero(t *testing.T) {
	divide := calculator.Divide{}
	runCalculationErrorCases(t, []calculationErrorCase{
		{"positive by zero", divide, 1, 0, calculator.ErrDivisionByZero},
		{"by negative zero", divide, 1, math.Copysign(0, -1), calculator.ErrDivisionByZero},
		{"zero by zero", divide, 0, 0, calculator.ErrDivisionByZero},
	})
}
