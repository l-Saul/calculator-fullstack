package calculator

// Subtract is the difference A - B.
type Subtract struct{ binary }

func (Subtract) Name() string {
	return "subtract"
}

func (Subtract) Apply(operands Operands) (float64, error) {
	return operands.A - operands.B, nil
}
