package calculator

// Divide is the quotient A / B. A zero divisor, including negative zero,
// returns ErrDivisionByZero.
type Divide struct{ binary }

func (Divide) Name() string {
	return "divide"
}

func (Divide) Apply(operands Operands) (float64, error) {
	if operands.B == 0 {
		return 0, ErrDivisionByZero
	}
	return operands.A / operands.B, nil
}
