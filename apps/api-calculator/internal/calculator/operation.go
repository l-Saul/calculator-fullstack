package calculator

// Operation is an arithmetic operation. Name is the stable identifier
// clients use to call it. Arity is how many operands it takes, 2 for A and
// B or 1 for A alone.
type Operation interface {
	Name() string
	Arity() int
	Apply(operands Operands) (float64, error)
}

// Operands holds the numbers of a calculation. Operations with arity 1
// read only A.
type Operands struct {
	A float64
	B float64
}

// binary and unary are embedded by every operation to declare its arity,
// so that rule is written once instead of in each operation.
type binary struct{}

func (binary) Arity() int {
	return 2
}

type unary struct{}

func (unary) Arity() int {
	return 1
}

// Operations returns every operation the service offers.
func Operations() []Operation {
	return []Operation{
		Add{}, Subtract{}, Multiply{}, Divide{},
		Power{}, SquareRoot{}, Percentage{},
	}
}
