package calculator

import "math"

// Power is A raised to the exponent B. Zero raised to a negative exponent
// means dividing by zero and returns ErrDivisionByZero. A negative base
// with a fractional exponent, such as (-8)^0.5, has no real result and
// returns ErrNotRealNumber.
type Power struct{ binary }

func (Power) Name() string {
	return "power"
}

func (Power) Apply(operands Operands) (float64, error) {
	base, exponent := operands.A, operands.B

	if base == 0 && exponent < 0 {
		return 0, ErrDivisionByZero
	}
	if base < 0 && exponent != math.Trunc(exponent) {
		return 0, ErrNotRealNumber
	}
	return math.Pow(base, exponent), nil
}
