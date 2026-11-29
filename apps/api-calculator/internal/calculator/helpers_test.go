package calculator_test

import (
	"errors"
	"math"
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

type calculationCase struct {
	name      string
	operation calculator.Operation
	a, b      float64
	want      float64
}

// run also compares the sign bit, so a result of -0 fails when 0 is expected.
func (tc calculationCase) run(t *testing.T) {
	got, err := calculator.Calculate(tc.operation, calculator.Operands{A: tc.a, B: tc.b})
	if err != nil {
		t.Fatalf("Calculate(%s, %v, %v) error = %v", tc.operation.Name(), tc.a, tc.b, err)
	}
	if got != tc.want || math.Signbit(got) != math.Signbit(tc.want) {
		t.Errorf("Calculate(%s, %v, %v) = %v, want %v", tc.operation.Name(), tc.a, tc.b, got, tc.want)
	}
}

type calculationErrorCase struct {
	name      string
	operation calculator.Operation
	a, b      float64
	wantErr   error
}

func (tc calculationErrorCase) run(t *testing.T) {
	got, err := calculator.Calculate(tc.operation, calculator.Operands{A: tc.a, B: tc.b})
	if !errors.Is(err, tc.wantErr) {
		t.Errorf("Calculate(%s, %v, %v) = (%v, %v), want error %v", tc.operation.Name(), tc.a, tc.b, got, err, tc.wantErr)
	}
}

func runCalculationCases(t *testing.T, cases []calculationCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func runCalculationErrorCases(t *testing.T, cases []calculationErrorCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
