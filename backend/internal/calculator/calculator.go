// Package calculator implements the arithmetic operations. It knows nothing
// about HTTP or JSON, so the rules can be tested on their own.
//
// Numbers come in and go out as finite float64s. In between they are fractions,
// so 0.1 + 0.2 is 0.3 and 1 / 3 * 3 is 1. Only roots, fractional powers and very
// long powers are computed in floating point.
package calculator

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
)

var (
	ErrUnknownOperation = errors.New("unknown operation")
	ErrOperandCount     = errors.New("wrong number of operands")
	ErrDivisionByZero   = errors.New("cannot divide by zero")
	ErrNegativeRoot     = errors.New("cannot take the square root of a negative number")
	ErrUndefined        = errors.New("result is not a real number")
	ErrOverflow         = errors.New("result is too large")
)

// maxExactPowerBits limits the size of an exact power. Beyond it, a result has
// far more digits than float64 can hold, so exactness would gain nothing.
const maxExactPowerBits = 2048

type operation struct {
	arity int
	// precedence orders operators inside an expression: higher binds tighter.
	// Zero means the operation cannot be used as an operator.
	precedence int
	apply      func(x []*big.Rat) (*big.Rat, error)
}

// operations is the single place where an operation is registered.
var operations = map[string]operation{
	"add":        {2, 1, exact((*big.Rat).Add)},
	"subtract":   {2, 1, exact((*big.Rat).Sub)},
	"multiply":   {2, 2, exact((*big.Rat).Mul)},
	"divide":     {2, 2, divide},
	"power":      {2, 3, power},
	"percentage": {2, 2, percentage},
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

	result, err := op.apply(toRats(operands))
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
	numbers := toRats(operands)
	values := []*big.Rat{numbers[0]}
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
		values = append(values, numbers[i+1])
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

// finish rounds a result to the nearest float64.
func finish(result *big.Rat) (float64, error) {
	f, _ := result.Float64()
	if math.IsInf(f, 0) {
		return 0, ErrOverflow
	}
	return f, nil
}

// toRats reads each float64 as the decimal number it was written as: 0.1 becomes
// 1/10, not the nearest binary fraction. The operands must be finite.
func toRats(operands []float64) []*big.Rat {
	rats := make([]*big.Rat, len(operands))
	for i, operand := range operands {
		rats[i], _ = new(big.Rat).SetString(strconv.FormatFloat(operand, 'g', -1, 64))
	}
	return rats
}

// fromFloat takes the result of a floating-point function back to a fraction.
func fromFloat(f float64) (*big.Rat, error) {
	if math.IsNaN(f) {
		return nil, ErrUndefined
	}
	if math.IsInf(f, 0) {
		return nil, ErrOverflow
	}
	return toRats([]float64{f})[0], nil
}

// exact adapts a method such as (*big.Rat).Add, which stores into its receiver.
func exact(method func(z, x, y *big.Rat) *big.Rat) func([]*big.Rat) (*big.Rat, error) {
	return func(x []*big.Rat) (*big.Rat, error) {
		return method(new(big.Rat), x[0], x[1]), nil
	}
}

func divide(x []*big.Rat) (*big.Rat, error) {
	if x[1].Sign() == 0 {
		return nil, ErrDivisionByZero
	}
	return new(big.Rat).Quo(x[0], x[1]), nil
}

func percentage(x []*big.Rat) (*big.Rat, error) {
	product := new(big.Rat).Mul(x[0], x[1])
	return product.Quo(product, big.NewRat(100, 1)), nil
}

func power(x []*big.Rat) (*big.Rat, error) {
	if x[0].Sign() == 0 && x[1].Sign() < 0 {
		return nil, ErrDivisionByZero // 0^-n is 1/0^n
	}
	if result, ok := exactPower(x[0], x[1]); ok {
		return result, nil
	}
	base, _ := x[0].Float64()
	exponent, _ := x[1].Float64()
	return fromFloat(math.Pow(base, exponent))
}

// exactPower handles whole exponents, unless the result would be too long.
func exactPower(base, exponent *big.Rat) (*big.Rat, bool) {
	n := new(big.Int).Abs(exponent.Num())
	bits := max(base.Num().BitLen(), base.Denom().BitLen())
	size := new(big.Int).Mul(n, big.NewInt(int64(bits)))
	if !exponent.IsInt() || size.Cmp(big.NewInt(maxExactPowerBits)) > 0 {
		return nil, false
	}

	num := new(big.Int).Exp(base.Num(), n, nil)
	denom := new(big.Int).Exp(base.Denom(), n, nil)
	if exponent.Sign() < 0 {
		num, denom = denom, num
	}
	return new(big.Rat).SetFrac(num, denom), true
}

func sqrt(x []*big.Rat) (*big.Rat, error) {
	if x[0].Sign() < 0 {
		return nil, ErrNegativeRoot
	}
	f, _ := x[0].Float64()
	return fromFloat(math.Sqrt(f))
}
