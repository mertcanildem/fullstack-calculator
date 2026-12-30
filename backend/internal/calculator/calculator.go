// Package calculator implements the arithmetic operations. It knows nothing
// about HTTP or JSON, so the rules can be tested on their own.
package calculator

import (
	"errors"
	"fmt"
	"math"
)

var (
	ErrUnknownOperation = errors.New("unknown operation")
	ErrOperandCount     = errors.New("wrong number of operands")
	ErrDivisionByZero   = errors.New("cannot divide by zero")
	ErrNegativeRoot     = errors.New("cannot take the square root of a negative number")
	ErrUndefined        = errors.New("result is not a real number")
	ErrOverflow         = errors.New("result is too large")
)

type operation struct {
	arity int
	apply func(x []float64) (float64, error)
}

// operations is the single place where an operation is registered.
var operations = map[string]operation{
	"add":        {2, func(x []float64) (float64, error) { return x[0] + x[1], nil }},
	"subtract":   {2, func(x []float64) (float64, error) { return x[0] - x[1], nil }},
	"multiply":   {2, func(x []float64) (float64, error) { return x[0] * x[1], nil }},
	"divide":     {2, divide},
	"power":      {2, power},
	"percentage": {2, func(x []float64) (float64, error) { return x[0] * x[1] / 100, nil }},
	"sqrt":       {1, sqrt},
}

// Calculate applies the named operation to the operands. On success the result
// is always finite, so it can be encoded as JSON.
func Calculate(name string, operands ...float64) (float64, error) {
	op, ok := operations[name]
	if !ok {
		return 0, fmt.Errorf("%w: %q", ErrUnknownOperation, name)
	}
	if len(operands) != op.arity {
		return 0, fmt.Errorf("%w: %s needs %d, got %d", ErrOperandCount, name, op.arity, len(operands))
	}

	result, err := op.apply(operands)
	switch {
	case err != nil:
		return 0, err
	case math.IsNaN(result):
		return 0, ErrUndefined
	case math.IsInf(result, 0):
		return 0, ErrOverflow
	case result == 0:
		return 0, nil // turns negative zero into zero
	}
	return result, nil
}

func divide(x []float64) (float64, error) {
	if x[1] == 0 {
		return 0, ErrDivisionByZero
	}
	return x[0] / x[1], nil
}

func power(x []float64) (float64, error) {
	if x[0] == 0 && x[1] < 0 {
		return 0, ErrDivisionByZero // 0^-n is 1/0^n
	}
	return math.Pow(x[0], x[1]), nil
}

func sqrt(x []float64) (float64, error) {
	if x[0] < 0 {
		return 0, ErrNegativeRoot
	}
	return math.Sqrt(x[0]), nil
}
