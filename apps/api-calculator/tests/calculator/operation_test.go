package calculator_test

import (
	"slices"
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

func TestOperationsListsTheFourBasicOperations(t *testing.T) {
	var names []string
	for _, operation := range calculator.Operations() {
		names = append(names, operation.Name())
	}

	want := []string{"add", "subtract", "multiply", "divide"}
	if !slices.Equal(names, want) {
		t.Errorf("operation names = %v, want %v", names, want)
	}
}
