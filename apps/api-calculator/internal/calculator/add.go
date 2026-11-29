package calculator

// Add is the sum A + B.
type Add struct{ binary }

func (Add) Name() string {
	return "add"
}

func (Add) Apply(operands Operands) (float64, error) {
	return operands.A + operands.B, nil
}
