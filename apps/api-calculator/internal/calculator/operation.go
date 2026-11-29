package calculator

import (
	"math"
	"strconv"
)

// significantDigits is the largest precision float64 keeps for every
// decimal number. Rounding to it removes binary noise, so 0.1 + 0.2
// returns 0.3 instead of 0.30000000000000004.
const significantDigits = 15

// Operation is an arithmetic operation. Name is the stable identifier
// clients use to call it. Arity is how many operands it takes, 2 for A and
// B or 1 for A alone.
type Operation interface {
	Name() string
	Arity() int
	Apply(operands Operands) (float64, error)
}

// Operands holds the numbers of a calculation. Operations with arity 1
// read only A.
type Operands struct {
	A float64
	B float64
}

// binary and unary are embedded by every operation to declare its arity,
// so that rule is written once instead of in each operation.
type binary struct{}

func (binary) Arity() int {
	return 2
}

type unary struct{}

func (unary) Arity() int {
	return 1
}

// Operations returns every operation the service offers.
func Operations() []Operation {
	return []Operation{
		Add{}, Subtract{}, Multiply{}, Divide{},
		Power{}, SquareRoot{}, Percentage{},
	}
}

// Calculate applies operation to operands. The result is rounded to 15
// significant digits and negative zero becomes zero. A result that does
// not fit in a float64 returns ErrResultOutOfRange.
func Calculate(operation Operation, operands Operands) (float64, error) {
	result, err := operation.Apply(operands)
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
