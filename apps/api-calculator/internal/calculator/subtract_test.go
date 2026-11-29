package calculator_test

import (
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

func TestSubtract(t *testing.T) {
	subtract := calculator.Subtract{}
	runCalculationCases(t, []calculationCase{
		{"smaller from larger", subtract, 5, 3, 2},
		{"larger from smaller", subtract, 3, 5, -2},
		{"subtracting a negative adds", subtract, -2, -3, 1},
		{"decimals", subtract, 5.75, 2.5, 3.25},
	})
}
