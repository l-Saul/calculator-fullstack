package calculator_test

import (
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

func TestMultiply(t *testing.T) {
	multiply := calculator.Multiply{}
	runCalculationCases(t, []calculationCase{
		{"decimal factor", multiply, 4, 2.5, 10},
		{"negative times positive", multiply, -3, 3, -9},
		{"negative times negative", multiply, -3, -3, 9},
		{"fractions", multiply, 0.5, 0.25, 0.125},
	})
}
