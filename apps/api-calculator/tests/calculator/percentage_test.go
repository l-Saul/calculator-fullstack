package calculator_test

import (
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

func TestPercentage(t *testing.T) {
	percentage := calculator.Percentage{}
	runCalculationCases(t, []calculationCase{
		{"whole percent", percentage, 20, 150, 30},
		{"decimal percent", percentage, 12.5, 80, 10},
		{"one hundred percent", percentage, 100, 42, 42},
		{"more than one hundred percent", percentage, 200, 50, 100},
		{"zero percent", percentage, 0, 999, 0},
		{"negative percent", percentage, -10, 50, -5},
		{"percent of a negative number", percentage, 50, -8, -4},
		{"decimals without binary noise", percentage, 15, 19.99, 2.9985},
		{"large base does not overflow", percentage, 10, 1e308, 1e307},
	})
}

func TestPercentageErrors(t *testing.T) {
	percentage := calculator.Percentage{}
	runCalculationErrorCases(t, []calculationErrorCase{
		{"result above the float64 limit", percentage, 1e308, 1e308, calculator.ErrResultOutOfRange},
	})
}
