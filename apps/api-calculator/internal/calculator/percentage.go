package calculator

// Percentage is A percent of B, so A = 20 and B = 150 gives 30. Dividing
// before multiplying keeps A * B from overflowing when the result itself
// fits in a float64.
type Percentage struct{ binary }

func (Percentage) Name() string {
	return "percentage"
}

func (Percentage) Apply(operands Operands) (float64, error) {
	return operands.A / 100 * operands.B, nil
}
