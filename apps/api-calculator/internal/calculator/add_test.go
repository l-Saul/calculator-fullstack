package calculator_test

import (
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

func TestAdd(t *testing.T) {
	add := calculator.Add{}
	runCalculationCases(t, []calculationCase{
		{"two positive numbers", add, 2, 3, 5},
		{"two negative numbers", add, -2, -3, -5},
		{"opposite signs", add, -2, 5, 3},
		{"decimals", add, 1.5, 2.25, 3.75},
	})
}
