package calculator_test

import (
	"math"
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

func TestCalculateRoundsToFifteenSignificantDigits(t *testing.T) {
	runCalculationCases(t, []calculationCase{
		{"0.1 + 0.2", calculator.Add{}, 0.1, 0.2, 0.3},
		{"1.1 * 1.1", calculator.Multiply{}, 1.1, 1.1, 1.21},
		{"0.3 / 0.1", calculator.Divide{}, 0.3, 0.1, 3},
		{"1 / 3 keeps 15 digits", calculator.Divide{}, 1, 3, 0.333333333333333},
		{"square root of 2 keeps 15 digits", calculator.SquareRoot{}, 2, 0, 1.4142135623731},
	})
}

func TestCalculateNeverReturnsNegativeZero(t *testing.T) {
	negativeZero := math.Copysign(0, -1)
	runCalculationCases(t, []calculationCase{
		{"0 * -5", calculator.Multiply{}, 0, -5, 0},
		{"0 / -5", calculator.Divide{}, 0, -5, 0},
		{"square root of -0", calculator.SquareRoot{}, negativeZero, 0, 0},
		{"0 percent of -8", calculator.Percentage{}, 0, -8, 0},
	})
}

// Results that float64 can hold are returned even at its limits. A result
// too small to represent becomes zero, as on a calculator display, while
// a result too large is an error.
func TestCalculateAtTheLimitsOfFloat64(t *testing.T) {
	runCalculationCases(t, []calculationCase{
		{"largest float64 is kept", calculator.Add{}, math.MaxFloat64, 0, math.MaxFloat64},
		{"most negative float64 is kept", calculator.Add{}, -math.MaxFloat64, 0, -math.MaxFloat64},
		{"result too small becomes zero", calculator.Multiply{}, 1e-200, 1e-200, 0},
	})
	runCalculationErrorCases(t, []calculationErrorCase{
		{"sum above the limit", calculator.Add{}, math.MaxFloat64, math.MaxFloat64, calculator.ErrResultOutOfRange},
		{"product below the limit", calculator.Multiply{}, -1e308, 10, calculator.ErrResultOutOfRange},
		{"power above the limit", calculator.Power{}, 10, 400, calculator.ErrResultOutOfRange},
	})
}
