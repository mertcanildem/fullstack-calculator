package calculator

import (
	"errors"
	"math"
	"testing"
)

func TestCalculate(t *testing.T) {
	tests := []struct {
		name     string
		op       string
		operands []float64
		want     float64
	}{
		{"add", "add", []float64{2, 3}, 5},
		{"add negatives", "add", []float64{-2, -3}, -5},
		{"add decimals", "add", []float64{0.1, 0.2}, 0.3},
		{"subtract", "subtract", []float64{2, 3}, -1},
		{"multiply", "multiply", []float64{4, 2.5}, 10},
		{"divide", "divide", []float64{7, 2}, 3.5},
		{"divide zero by a number", "divide", []float64{0, 5}, 0},
		{"power", "power", []float64{2, 10}, 1024},
		{"power with a negative exponent", "power", []float64{2, -1}, 0.5},
		{"zero to the zero", "power", []float64{0, 0}, 1},
		{"sqrt", "sqrt", []float64{9}, 3},
		{"sqrt of zero", "sqrt", []float64{0}, 0},
		{"percentage", "percentage", []float64{20, 50}, 10},
		{"percentage over 100", "percentage", []float64{150, 80}, 120},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Calculate(tt.op, tt.operands...)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if math.Abs(got-tt.want) > 1e-12 {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCalculateErrors(t *testing.T) {
	tests := []struct {
		name     string
		op       string
		operands []float64
		want     error
	}{
		{"unknown operation", "modulo", []float64{1, 2}, ErrUnknownOperation},
		{"too few operands", "add", []float64{1}, ErrOperandCount},
		{"too many operands", "sqrt", []float64{4, 2}, ErrOperandCount},
		{"divide by zero", "divide", []float64{1, 0}, ErrDivisionByZero},
		{"zero divided by zero", "divide", []float64{0, 0}, ErrDivisionByZero},
		{"zero to a negative power", "power", []float64{0, -1}, ErrDivisionByZero},
		{"root of a negative", "sqrt", []float64{-9}, ErrNegativeRoot},
		{"fractional power of a negative", "power", []float64{-8, 0.5}, ErrUndefined},
		{"overflow", "multiply", []float64{math.MaxFloat64, 2}, ErrOverflow},
		{"negative overflow", "multiply", []float64{-math.MaxFloat64, 2}, ErrOverflow},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Calculate(tt.op, tt.operands...); !errors.Is(err, tt.want) {
				t.Errorf("got error %v, want %v", err, tt.want)
			}
		})
	}
}

func TestCalculateNeverReturnsNegativeZero(t *testing.T) {
	got, err := Calculate("multiply", 0, -5)
	if err != nil || math.Signbit(got) {
		t.Errorf("got %v (error %v), want positive zero", got, err)
	}
}

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name      string
		operands  []float64
		operators []string
		want      float64
	}{
		{"single number", []float64{7}, nil, 7},
		{"multiply before add", []float64{2, 3, 4}, []string{"add", "multiply"}, 14},
		{"multiply first already", []float64{2, 3, 4}, []string{"multiply", "add"}, 10},
		{"divide before subtract", []float64{10, 6, 3}, []string{"subtract", "divide"}, 8},
		{"power before multiply", []float64{2, 3, 2}, []string{"multiply", "power"}, 18},
		{"percentage before add", []float64{100, 20, 50}, []string{"add", "percentage"}, 110},
		{"subtract from left to right", []float64{10, 3, 2}, []string{"subtract", "subtract"}, 5},
		{"divide from left to right", []float64{24, 4, 3}, []string{"divide", "divide"}, 2},
		{"power from right to left", []float64{2, 3, 2}, []string{"power", "power"}, 512},
		{"all levels", []float64{1, 2, 3, 2, 6}, []string{"add", "multiply", "power", "divide"}, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Evaluate(tt.operands, tt.operators)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if math.Abs(got-tt.want) > 1e-12 {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEvaluateErrors(t *testing.T) {
	tests := []struct {
		name      string
		operands  []float64
		operators []string
		want      error
	}{
		{"nothing", nil, nil, ErrOperandCount},
		{"missing operand", []float64{1, 2}, []string{"add", "add"}, ErrOperandCount},
		{"missing operator", []float64{1, 2, 3}, []string{"add"}, ErrOperandCount},
		{"unknown operator", []float64{1, 2}, []string{"modulo"}, ErrUnknownOperation},
		{"sqrt is not an operator", []float64{1, 2}, []string{"sqrt"}, ErrUnknownOperation},
		{"division by zero in the middle", []float64{1, 8, 0, 2}, []string{"add", "divide", "add"}, ErrDivisionByZero},
		{"division by zero at the end", []float64{1, 8, 0}, []string{"add", "divide"}, ErrDivisionByZero},
		{"overflow", []float64{math.MaxFloat64, 10}, []string{"multiply"}, ErrOverflow},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Evaluate(tt.operands, tt.operators); !errors.Is(err, tt.want) {
				t.Errorf("got error %v, want %v", err, tt.want)
			}
		})
	}
}

func TestEvaluateLeavesItsInputAlone(t *testing.T) {
	operands := []float64{2, 3, 4}
	if _, err := Evaluate(operands, []string{"multiply", "add"}); err != nil {
		t.Fatal(err)
	}
	if operands[0] != 2 || operands[1] != 3 || operands[2] != 4 {
		t.Errorf("operands changed to %v", operands)
	}
}
