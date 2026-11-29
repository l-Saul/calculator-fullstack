package calculator_test

import (
	"slices"
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

func TestOperationsListsEveryOperation(t *testing.T) {
	var names []string
	for _, operation := range calculator.Operations() {
		names = append(names, operation.Name())
	}

	want := []string{"add", "subtract", "multiply", "divide", "power", "sqrt", "percentage"}
	if !slices.Equal(names, want) {
		t.Errorf("operation names = %v, want %v", names, want)
	}
}

func TestOnlySquareRootTakesOneOperand(t *testing.T) {
	for _, operation := range calculator.Operations() {
		want := 2
		if operation.Name() == "sqrt" {
			want = 1
		}
		if got := operation.Arity(); got != want {
			t.Errorf("%s arity = %d, want %d", operation.Name(), got, want)
		}
	}
}
