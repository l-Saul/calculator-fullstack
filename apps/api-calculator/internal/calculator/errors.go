package calculator

import "errors"

// Errors caused by valid numbers that have no valid result.
var (
	ErrDivisionByZero   = errors.New("division by zero is not allowed")
	ErrResultOutOfRange = errors.New("result is outside the range of supported numbers")
)
