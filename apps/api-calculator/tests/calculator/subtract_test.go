package calculator_test

import (
	"math"
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

func TestSubtract(t *testing.T) {
	subtract := calculator.Subtract{}
	runCalculationCases(t, []calculationCase{
		{"positive result", subtract, 5, 3, 2},
		{"negative result", subtract, 3, 5, -2},
		{"negative operands", subtract, -2, -3, 1},
		{"equal numbers give positive zero", subtract, -5, -5, 0},
		{"decimals without binary noise", subtract, 0.3, 0.1, 0.2},
	})
}

func TestSubtractErrors(t *testing.T) {
	subtract := calculator.Subtract{}
	runCalculationErrorCases(t, []calculationErrorCase{
		{"difference below the float64 limit", subtract, -math.MaxFloat64, math.MaxFloat64, calculator.ErrResultOutOfRange},
		{"difference above the float64 limit", subtract, math.MaxFloat64, -math.MaxFloat64, calculator.ErrResultOutOfRange},
	})
}
