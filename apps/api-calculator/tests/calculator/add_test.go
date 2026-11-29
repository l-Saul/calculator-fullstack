package calculator_test

import (
	"math"
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

func TestAdd(t *testing.T) {
	add := calculator.Add{}
	runCalculationCases(t, []calculationCase{
		{"positive numbers", add, 2, 3, 5},
		{"negative numbers", add, -2, -3, -5},
		{"mixed signs", add, -2, 5, 3},
		{"zero", add, 0, 7, 7},
		{"decimals without binary noise", add, 0.1, 0.2, 0.3},
		{"large numbers", add, 1e15, 1e15, 2e15},
		{"value at the float64 limit", add, math.MaxFloat64, 0, math.MaxFloat64},
	})
}

func TestAddErrors(t *testing.T) {
	add := calculator.Add{}
	runCalculationErrorCases(t, []calculationErrorCase{
		{"sum above the float64 limit", add, math.MaxFloat64, math.MaxFloat64, calculator.ErrResultOutOfRange},
		{"sum below the float64 limit", add, -math.MaxFloat64, -math.MaxFloat64, calculator.ErrResultOutOfRange},
	})
}
