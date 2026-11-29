package calculator_test

import (
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

func TestSquareRoot(t *testing.T) {
	sqrt := calculator.SquareRoot{}
	runCalculationCases(t, []calculationCase{
		{"perfect square", sqrt, 9, 0, 3},
		{"fraction", sqrt, 0.25, 0, 0.5},
		{"zero", sqrt, 0, 0, 0},
		{"B is ignored", sqrt, 16, 100, 4},
	})
}

func TestSquareRootOfNegativeNumbers(t *testing.T) {
	sqrt := calculator.SquareRoot{}
	runCalculationErrorCases(t, []calculationErrorCase{
		{"negative integer", sqrt, -4, 0, calculator.ErrNotRealNumber},
		{"negative number close to zero", sqrt, -0.0001, 0, calculator.ErrNotRealNumber},
	})
}
