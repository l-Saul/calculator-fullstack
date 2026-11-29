package calculator

// Subtract is the difference a - b.
type Subtract struct{}

func (Subtract) Name() string {
	return "subtract"
}

func (Subtract) Apply(a, b float64) (float64, error) {
	return a - b, nil
}
