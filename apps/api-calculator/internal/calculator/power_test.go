package calculator_test

import (
	"math"
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

// Zero to the power zero follows the usual convention of 1, which is also
// what math.Pow returns.
func TestPower(t *testing.T) {
	power := calculator.Power{}
	runCalculationCases(t, []calculationCase{
		{"integer exponent", power, 2, 10, 1024},
		{"negative exponent", power, 2, -2, 0.25},
		{"fractional exponent", power, 9, 0.5, 3},
		{"negative base with odd exponent", power, -2, 3, -8},
		{"negative base with even exponent", power, -2, 4, 16},
		{"zero base", power, 0, 3, 0},
		{"zero to the zero", power, 0, 0, 1},
	})
}

// A negative base with any fractional exponent is rejected. That includes
// (-8)^(1/3), whose real cube root is -2, because 1/3 has no exact float64
// form and the rule cannot tell which fractions have real results.
func TestPowerErrors(t *testing.T) {
	power := calculator.Power{}
	runCalculationErrorCases(t, []calculationErrorCase{
		{"zero to a negative exponent", power, 0, -1, calculator.ErrDivisionByZero},
		{"negative zero to a negative exponent", power, math.Copysign(0, -1), -2, calculator.ErrDivisionByZero},
		{"negative base with exponent 0.5", power, -8, 0.5, calculator.ErrNotRealNumber},
		{"negative base with exponent 1/3", power, -8, 1.0 / 3, calculator.ErrNotRealNumber},
	})
}
