package workloads

import (
	"context"
	"errors"
)

// MaxN keeps even the intermediate products of the reference within uint64.
const MaxN = 2000000

func Squares(ctx context.Context, first, last uint64) (uint64, error) {
	if first == 0 || last < first || last > MaxN {
		return 0, errors.New("invalid range")
	}
	var sum uint64
	for i := first; i <= last; i++ {
		if i%4096 == 0 {
			if err := ctx.Err(); err != nil {
				return 0, err
			}
		}
		sum += i * i
	}
	return sum, nil
}

func Reference(n uint64) uint64 { return n * (n + 1) * (2*n + 1) / 6 }
