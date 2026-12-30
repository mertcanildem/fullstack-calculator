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
