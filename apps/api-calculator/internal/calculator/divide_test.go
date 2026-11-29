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
		{"negative quotient", divide, -9, 3, -3},
		{"repeating decimal is rounded to 15 digits", divide, 1, 3, 0.333333333333333},
		{"decimals without binary noise", divide, 0.3, 0.1, 3},
		{"zero divided by a number", divide, 0, 5, 0},
		{"zero divided by a negative gives positive zero", divide, 0, -5, 0},
	})
}

func TestDivideErrors(t *testing.T) {
	divide := calculator.Divide{}
	runCalculationErrorCases(t, []calculationErrorCase{
		{"by zero", divide, 1, 0, calculator.ErrDivisionByZero},
		{"by negative zero", divide, 1, math.Copysign(0, -1), calculator.ErrDivisionByZero},
		{"zero by zero", divide, 0, 0, calculator.ErrDivisionByZero},
		{"quotient above the float64 limit", divide, 1e308, 0.1, calculator.ErrResultOutOfRange},
	})
}
