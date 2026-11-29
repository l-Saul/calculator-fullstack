package calculator_test

import (
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

// The last case only passes when the percentage divides before it
// multiplies, since 10 * 1e308 overflows before the division by 100.
func TestPercentage(t *testing.T) {
	percentage := calculator.Percentage{}
	runCalculationCases(t, []calculationCase{
		{"whole percent", percentage, 20, 150, 30},
		{"decimal percent", percentage, 12.5, 80, 10},
		{"more than one hundred percent", percentage, 200, 50, 100},
		{"negative percent", percentage, -10, 50, -5},
		{"large base does not overflow", percentage, 10, 1e308, 1e307},
	})
}
