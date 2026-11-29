package calculator_test

import (
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

func TestMultiply(t *testing.T) {
	multiply := calculator.Multiply{}
	runCalculationCases(t, []calculationCase{
		{"positive numbers", multiply, 4, 2.5, 10},
		{"negative and positive", multiply, -3, 3, -9},
		{"two negatives", multiply, -3, -3, 9},
		{"decimals without binary noise", multiply, 1.1, 1.1, 1.21},
		{"zero times negative gives positive zero", multiply, 0, -5, 0},
		{"result too small becomes zero", multiply, 1e-200, 1e-200, 0},
	})
}

func TestMultiplyErrors(t *testing.T) {
	multiply := calculator.Multiply{}
	runCalculationErrorCases(t, []calculationErrorCase{
		{"product above the float64 limit", multiply, 1e308, 10, calculator.ErrResultOutOfRange},
		{"product below the float64 limit", multiply, -1e308, 10, calculator.ErrResultOutOfRange},
	})
}
