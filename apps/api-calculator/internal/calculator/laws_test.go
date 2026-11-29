package calculator_test

import (
	"errors"
	"fmt"
	"math"
	"testing"

	"github.com/l-Saul/calculator-fullstack/apps/api-calculator/internal/calculator"
)

// lawSamples mixes signs, zeros, decimals with no exact binary form and
// magnitudes up to the float64 limit, where rounding and overflow happen.
var lawSamples = []float64{
	0, math.Copysign(0, -1), 1, -1, 2, -2.5, 0.1, 0.3, 7, -9, 3.14159,
	1e-10, 123456.789, -98765.4321, 1e15, 1e150, -1e200, 1e300, math.MaxFloat64,
}

// FuzzArithmeticLaws checks rules of arithmetic on every pair of samples,
// instead of comparing with values computed the same way as the code. The
// samples run with go test, and go test -fuzz=FuzzArithmeticLaws
// ./internal/calculator searches for pairs that break a rule.
func FuzzArithmeticLaws(f *testing.F) {
	for _, a := range lawSamples {
		for _, b := range lawSamples {
			f.Add(a, b)
		}
	}
	f.Fuzz(checkArithmeticLaws)
}

// checkArithmeticLaws skips non-finite numbers, which the API never
// receives, and numbers below 1e-290, where float64 itself keeps fewer
// than 15 significant digits.
func checkArithmeticLaws(t *testing.T, a, b float64) {
	if !isFinite(a) || !isFinite(b) || isTiny(a) || isTiny(b) {
		t.Skip("outside the numbers the calculator promises to handle")
	}

	laws := lawChecker{t: t, a: a, b: b}
	laws.checkCommutativity()
	laws.checkIdentities()
	laws.checkInverses()
	laws.checkSigns()
	laws.checkSquareRoot()
	laws.checkPercentage()
}

type outcome struct {
	value float64
	err   error
}

func (o outcome) ok() bool {
	return o.err == nil
}

func (o outcome) negated() outcome {
	return outcome{value: -o.value, err: o.err}
}

func (o outcome) String() string {
	if o.ok() {
		return fmt.Sprint(o.value)
	}
	return "error: " + o.err.Error()
}

type lawChecker struct {
	t    *testing.T
	a, b float64
}

func (l lawChecker) checkCommutativity() {
	a, b := l.a, l.b
	l.exact("a + b = b + a", l.calc(calculator.Add{}, a, b), l.calc(calculator.Add{}, b, a))
	l.exact("a * b = b * a", l.calc(calculator.Multiply{}, a, b), l.calc(calculator.Multiply{}, b, a))
	l.exact("a - b = -(b - a)", l.calc(calculator.Subtract{}, a, b), l.calc(calculator.Subtract{}, b, a).negated())
}

// checkIdentities compares every neutral operation with a + 0, so they all
// must round a to the same value, and that value must stay close to a.
func (l lawChecker) checkIdentities() {
	a := l.a
	same := l.calc(calculator.Add{}, a, 0)

	l.close("a + 0 = a", same, outcome{value: a})
	l.exact("a - 0 = a", l.calc(calculator.Subtract{}, a, 0), same)
	l.exact("a * 1 = a", l.calc(calculator.Multiply{}, a, 1), same)
	l.exact("a / 1 = a", l.calc(calculator.Divide{}, a, 1), same)
	l.exact("a ^ 1 = a", l.calc(calculator.Power{}, a, 1), same)
	l.exact("100% of a = a", l.calc(calculator.Percentage{}, 100, a), same)

	l.exact("a * 0 = 0", l.calc(calculator.Multiply{}, a, 0), outcome{value: 0})
	l.exact("a - a = 0", l.calc(calculator.Subtract{}, a, a), outcome{value: 0})
	l.exact("0% of a = 0", l.calc(calculator.Percentage{}, 0, a), outcome{value: 0})
	l.exact("a ^ 0 = 1", l.calc(calculator.Power{}, a, 0), outcome{value: 1})
	if a != 0 {
		l.exact("a / a = 1", l.calc(calculator.Divide{}, a, a), outcome{value: 1})
	}
}

// checkInverses skips a quotient below 1e-290, which already lost digits
// and cannot be multiplied back to a.
func (l lawChecker) checkInverses() {
	a, b := l.a, l.b
	if b != 0 {
		quotient := l.calc(calculator.Divide{}, a, b)
		if quotient.ok() && !isTiny(quotient.value) && quotient.value != 0 {
			l.close("(a / b) * b = a", l.calc(calculator.Multiply{}, quotient.value, b), outcome{value: a})
		}
	}
	l.agree("a ^ 2 = a * a", l.calc(calculator.Power{}, a, 2), l.calc(calculator.Multiply{}, a, a))
	l.agree("a ^ -1 = 1 / a", l.calc(calculator.Power{}, a, -1), l.calc(calculator.Divide{}, 1, a))
}

func (l lawChecker) checkSigns() {
	a, b := l.a, l.b
	l.sign("sign of a * b", l.calc(calculator.Multiply{}, a, b))
	if b != 0 {
		l.sign("sign of a / b", l.calc(calculator.Divide{}, a, b))
	}
}

func (l lawChecker) checkSquareRoot() {
	a := l.a
	root := l.calc(calculator.SquareRoot{}, a, 0)
	l.agree("a ^ 0.5 = sqrt(a)", l.calc(calculator.Power{}, a, 0.5), root)

	if a < 0 {
		if !errors.Is(root.err, calculator.ErrNotRealNumber) {
			l.t.Errorf("sqrt(%v) = %v, want ErrNotRealNumber", a, root)
		}
		return
	}
	if !root.ok() || root.value < 0 {
		l.t.Errorf("sqrt(%v) = %v, want a number that is not negative", a, root)
		return
	}

	l.close("sqrt(a) * sqrt(a) = a", l.calc(calculator.Multiply{}, root.value, root.value), outcome{value: a})
	square := l.calc(calculator.Multiply{}, a, a)
	if square.ok() && !isTiny(square.value) {
		l.close("sqrt(a * a) = |a|", l.calc(calculator.SquareRoot{}, square.value, 0), outcome{value: math.Abs(a)})
	}
}

func (l lawChecker) checkPercentage() {
	a, b := l.a, l.b
	percentage := l.calc(calculator.Percentage{}, a, b)
	l.agree("a% of b = b% of a", percentage, l.calc(calculator.Percentage{}, b, a))

	product := l.calc(calculator.Multiply{}, a, b)
	if product.ok() {
		l.agree("a% of b = a * b / 100", percentage, l.calc(calculator.Divide{}, product.value, 100))
	}
}

// calc also enforces the rules every result follows: it is finite and it
// is never negative zero.
func (l lawChecker) calc(operation calculator.Operation, a, b float64) outcome {
	l.t.Helper()
	value, err := calculator.Calculate(operation, calculator.Operands{A: a, B: b})
	if err == nil && (!isFinite(value) || (value == 0 && math.Signbit(value))) {
		l.t.Errorf("%s(%v, %v) = %v, results must be finite and never -0", operation.Name(), a, b, value)
	}
	return outcome{value: value, err: err}
}

// exact requires the same value, or the same error, on both sides.
func (l lawChecker) exact(law string, x, y outcome) {
	l.t.Helper()
	if x.ok() != y.ok() || (x.ok() && x.value != y.value) || (!x.ok() && !errors.Is(x.err, y.err)) {
		l.fail(law, x, y)
	}
}

// close compares two successful results within rounding and ignores
// failures, for laws that only make sense when the result fits in float64.
func (l lawChecker) close(law string, x, y outcome) {
	l.t.Helper()
	if x.ok() && y.ok() && !approxEqual(x.value, y.value) {
		l.fail(law, x, y)
	}
}

// agree requires two results to be close, or both to fail with the same
// error. Near the float64 limit two formulas can round to opposite sides
// of it, so one overflow next to a result above 1e300 is accepted.
func (l lawChecker) agree(law string, x, y outcome) {
	l.t.Helper()
	switch {
	case x.ok() && y.ok():
		l.close(law, x, y)
	case !x.ok() && !y.ok():
		l.exact(law, x, y)
	case !overflowNextToHugeResult(x, y):
		l.fail(law, x, y)
	}
}

// sign requires a non-zero result to be negative exactly when one of the
// operands is negative.
func (l lawChecker) sign(law string, result outcome) {
	l.t.Helper()
	if !result.ok() || result.value == 0 {
		return
	}
	wantNegative := (l.a < 0) != (l.b < 0)
	if (result.value < 0) != wantNegative {
		l.t.Errorf("%s fails for a=%v, b=%v: got %v", law, l.a, l.b, result)
	}
}

func (l lawChecker) fail(law string, x, y outcome) {
	l.t.Helper()
	l.t.Errorf("%s fails for a=%v, b=%v: %v vs %v", law, l.a, l.b, x, y)
}

// approxEqual accepts a relative difference of 1e-12. Rounding to 15
// significant digits adds at most about 5e-15 per step, so a larger gap
// means a real error.
func approxEqual(x, y float64) bool {
	largest := math.Max(math.Abs(x), math.Abs(y))
	if largest < 1e-290 {
		return true
	}
	return math.Abs(x-y) <= 1e-12*largest
}

func overflowNextToHugeResult(x, y outcome) bool {
	succeeded, failed := x, y
	if !x.ok() {
		succeeded, failed = y, x
	}
	return errors.Is(failed.err, calculator.ErrResultOutOfRange) && math.Abs(succeeded.value) > 1e300
}

func isFinite(x float64) bool {
	return !math.IsInf(x, 0) && !math.IsNaN(x)
}

func isTiny(x float64) bool {
	return x != 0 && math.Abs(x) < 1e-290
}
