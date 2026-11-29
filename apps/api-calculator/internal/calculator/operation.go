package calculator

import (
	"math"
	"strconv"
)

// significantDigits is the largest precision float64 keeps for every
// decimal number. Rounding to it removes binary noise, so 0.1 + 0.2
// returns 0.3 instead of 0.30000000000000004.
const significantDigits = 15

// Operation is an arithmetic operation on two numbers. Name is the stable
// identifier clients use to call it.
type Operation interface {
	Name() string
	Apply(a, b float64) (float64, error)
}

// Operations returns every operation the service offers.
func Operations() []Operation {
	return []Operation{Add{}, Subtract{}, Multiply{}, Divide{}}
}

// Calculate applies operation to a and b. The result is rounded to 15
// significant digits and negative zero becomes zero. A result that does
// not fit in a float64 returns ErrResultOutOfRange.
func Calculate(operation Operation, a, b float64) (float64, error) {
	result, err := operation.Apply(a, b)
	if err != nil {
		return 0, err
	}
	if math.IsInf(result, 0) || math.IsNaN(result) {
		return 0, ErrResultOutOfRange
	}
	return normalize(result), nil
}

// normalize keeps the original value when rounding would push a number
// close to the float64 limit out of range.
func normalize(value float64) float64 {
	rounded, err := strconv.ParseFloat(strconv.FormatFloat(value, 'g', significantDigits, 64), 64)
	if err != nil {
		rounded = value
	}
	if rounded == 0 {
		return 0
	}
	return rounded
}
