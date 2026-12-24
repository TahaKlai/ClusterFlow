package workloads

import (
	"context"
	"testing"
)

func TestSquares(t *testing.T) {
	for _, n := range []uint64{1, 17, MaxN} {
		got, err := Squares(context.Background(), 1, n)
		if err != nil || got != Reference(n) {
			t.Fatal(n, got, err)
		}
	}
	for _, r := range [][2]uint64{{0, 1}, {2, 1}, {1, MaxN + 1}} {
		if _, err := Squares(context.Background(), r[0], r[1]); err == nil {
			t.Fatal(r)
		}
	}
}
func BenchmarkSquares(b *testing.B) {
	for b.Loop() {
		Squares(context.Background(), 1, MaxN)
	}
}
