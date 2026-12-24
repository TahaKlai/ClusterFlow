package workloads

import (
	"context"
	"math"
	"testing"
)

func TestPartitions(t *testing.T) {
	for _, s := range []Spec{{"matrix", 25, 19, 0}, {"pi", 100000, 42, 0}, {"integrate", 99999, 0, 0}, {"sort", 1009, 42, 0}, {"mandelbrot", 128, 0, 128}} {
		ref, e := s.Sequential(t.Context())
		if e != nil {
			t.Fatal(e)
		}
		if s.Kind == "pi" && math.Abs(4*float64(ref.Sum)/float64(s.N)-math.Pi) > .03 {
			t.Fatal(ref.Sum)
		}
		if s.Kind == "integrate" && math.Abs(float64(ref.Sum)/1e10/float64(s.N)-math.Pi) > 1e-8 {
			t.Fatal(ref.Sum)
		}
		var parts []Value
		for i := range uint64(7) {
			v, e := s.Compute(t.Context(), i*s.Units()/7+1, (i+1)*s.Units()/7)
			if e != nil {
				t.Fatal(e)
			}
			parts = append(parts, v)
		}
		if !s.Combine(parts).Equal(ref) {
			t.Fatal(s)
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, e := s.Sequential(ctx); e == nil {
			t.Fatal(s)
		}
	}
}
