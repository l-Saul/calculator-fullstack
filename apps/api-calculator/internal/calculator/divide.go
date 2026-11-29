package calculator

// Divide is the quotient a / b. A zero divisor, including negative zero,
// returns ErrDivisionByZero.
type Divide struct{}

func (Divide) Name() string {
	return "divide"
}

func (Divide) Apply(a, b float64) (float64, error) {
	if b == 0 {
		return 0, ErrDivisionByZero
	}
	return a / b, nil
}
