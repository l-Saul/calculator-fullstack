package calculator

// Multiply is the product a * b.
type Multiply struct{}

func (Multiply) Name() string {
	return "multiply"
}

func (Multiply) Apply(a, b float64) (float64, error) {
	return a * b, nil
}
