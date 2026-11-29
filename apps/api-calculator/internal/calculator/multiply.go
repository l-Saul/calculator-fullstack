package calculator

// Multiply is the product A * B.
type Multiply struct{ binary }

func (Multiply) Name() string {
	return "multiply"
}

func (Multiply) Apply(operands Operands) (float64, error) {
	return operands.A * operands.B, nil
}
