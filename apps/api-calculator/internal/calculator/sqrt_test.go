package calculator_test

import (
	"math"
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

func TestSquareRoot(t *testing.T) {
	sqrt := calculator.SquareRoot{}
	runCalculationCases(t, []calculationCase{
		{"perfect square", sqrt, 9, 0, 3},
		{"zero", sqrt, 0, 0, 0},
		{"negative zero gives positive zero", sqrt, math.Copysign(0, -1), 0, 0},
		{"fraction", sqrt, 0.25, 0, 0.5},
		{"irrational result rounded to 15 digits", sqrt, 2, 0, 1.4142135623731},
		{"large number", sqrt, 1e300, 0, 1e150},
		{"B is ignored", sqrt, 16, 100, 4},
	})
}

func TestSquareRootErrors(t *testing.T) {
	sqrt := calculator.SquareRoot{}
	runCalculationErrorCases(t, []calculationErrorCase{
		{"negative number", sqrt, -4, 0, calculator.ErrNotRealNumber},
		{"small negative number", sqrt, -0.0001, 0, calculator.ErrNotRealNumber},
		{"most negative float64", sqrt, -math.MaxFloat64, 0, calculator.ErrNotRealNumber},
	})
}
