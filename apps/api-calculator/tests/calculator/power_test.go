package calculator_test

import (
	"math"
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

func TestPower(t *testing.T) {
	power := calculator.Power{}
	runCalculationCases(t, []calculationCase{
		{"positive integer exponent", power, 2, 10, 1024},
		{"exponent zero", power, 5, 0, 1},
		{"zero to the zero is one", power, 0, 0, 1},
		{"zero to a positive exponent", power, 0, 3, 0},
		{"negative exponent", power, 2, -2, 0.25},
		{"fractional exponent", power, 9, 0.5, 3},
		{"irrational result rounded to 15 digits", power, 2, 0.5, 1.4142135623731},
		{"negative base with odd exponent", power, -2, 3, -8},
		{"negative base with even exponent", power, -2, 4, 16},
		{"decimal base without binary noise", power, 1.1, 2, 1.21},
		{"result too small becomes zero", power, 10, -400, 0},
	})
}

func TestPowerErrors(t *testing.T) {
	power := calculator.Power{}
	runCalculationErrorCases(t, []calculationErrorCase{
		{"zero to a negative exponent", power, 0, -1, calculator.ErrDivisionByZero},
		{"negative zero to a negative exponent", power, math.Copysign(0, -1), -2, calculator.ErrDivisionByZero},
		{"negative base with fractional exponent", power, -8, 0.5, calculator.ErrNotRealNumber},
		{"result above the float64 limit", power, 10, 400, calculator.ErrResultOutOfRange},
		{"huge exponent", power, 2, 1e10, calculator.ErrResultOutOfRange},
	})
}
