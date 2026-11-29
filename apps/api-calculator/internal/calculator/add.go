package calculator

// Add is the sum a + b.
type Add struct{}

func (Add) Name() string {
	return "add"
}

func (Add) Apply(a, b float64) (float64, error) {
	return a + b, nil
}
