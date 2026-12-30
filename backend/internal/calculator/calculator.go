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
	// precedence orders operators inside an expression: higher binds tighter.
	// Zero means the operation cannot be used as an operator.
	precedence int
	apply      func(x []float64) (float64, error)
}

// operations is the single place where an operation is registered.
var operations = map[string]operation{
	"add":        {2, 1, func(x []float64) (float64, error) { return x[0] + x[1], nil }},
	"subtract":   {2, 1, func(x []float64) (float64, error) { return x[0] - x[1], nil }},
	"multiply":   {2, 2, func(x []float64) (float64, error) { return x[0] * x[1], nil }},
	"divide":     {2, 2, divide},
	"power":      {2, 3, power},
	"percentage": {2, 2, func(x []float64) (float64, error) { return x[0] * x[1] / 100, nil }},
	"sqrt":       {1, 0, sqrt},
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
	if err != nil {
		return 0, err
	}
	return finish(result)
}

// Evaluate computes an expression such as 2 + 3 × 4, given as the operands
// [2 3 4] and the operators [add multiply] between them. Operators of equal
// precedence run from left to right, except power: 2 ^ 3 ^ 2 is 2 ^ (3 ^ 2).
func Evaluate(operands []float64, operators []string) (float64, error) {
	for _, name := range operators {
		if operations[name].precedence == 0 {
			return 0, fmt.Errorf("%w: %q is not an operator", ErrUnknownOperation, name)
		}
	}
	if len(operands) != len(operators)+1 {
		return 0, fmt.Errorf("%w: %d operators need %d, got %d",
			ErrOperandCount, len(operators), len(operators)+1, len(operands))
	}

	// Operators wait on a stack until one that binds less tightly follows.
	values := []float64{operands[0]}
	var waiting []string
	applyLast := func() error {
		left := len(values) - 2
		result, err := operations[waiting[len(waiting)-1]].apply(values[left:])
		if err != nil {
			return err
		}
		values = append(values[:left], result)
		waiting = waiting[:len(waiting)-1]
		return nil
	}

	for i, name := range operators {
		for len(waiting) > 0 && runsBefore(waiting[len(waiting)-1], name) {
			if err := applyLast(); err != nil {
				return 0, err
			}
		}
		waiting = append(waiting, name)
		values = append(values, operands[i+1])
	}
	for len(waiting) > 0 {
		if err := applyLast(); err != nil {
			return 0, err
		}
	}
	return finish(values[0])
}

// runsBefore reports whether the left of two neighbouring operators goes first.
func runsBefore(left, right string) bool {
	l, r := operations[left].precedence, operations[right].precedence
	return l > r || l == r && right != "power"
}

// finish makes sure that a result can be represented in JSON.
func finish(result float64) (float64, error) {
	switch {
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
