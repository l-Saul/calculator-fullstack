package calculator

import "math"

// SquareRoot is the square root of A. A negative number has no real square
// root and returns ErrNotRealNumber.
type SquareRoot struct{ unary }

func (SquareRoot) Name() string {
	return "sqrt"
}

func (SquareRoot) Apply(operands Operands) (float64, error) {
	if operands.A < 0 {
		return 0, ErrNotRealNumber
	}
	return math.Sqrt(operands.A), nil
}
