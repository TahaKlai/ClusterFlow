package workloads

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"slices"
)

type Spec struct {
	Kind             string
	N                uint64
	Seed, Iterations uint32
}
type Value struct {
	Sum  uint64
	Data []byte
}

func (s Spec) Valid() bool {
	if s.N < 1 {
		return false
	}
	switch s.Kind {
	case "", "pi", "integrate":
		return s.N <= MaxN
	case "matrix":
		return s.N <= 192
	case "sort":
		return s.N <= 32768
	case "mandelbrot":
		return s.N >= 64 && s.N <= 512 && s.N%4 == 0 && s.Iterations >= 8 && s.Iterations <= 255
	}
	return false
}

// A counter-based SplitMix64 sequence makes samples independent of partitioning.
func random(i uint64) uint32 {
	z := (i + 1) * 0x9e3779b97f4a7c15
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return uint32((z ^ (z >> 31)) >> 32)
}

var le = binary.LittleEndian

func (s Spec) Length(units uint64) int {
	switch s.Kind {
	case "matrix":
		return int(units * s.N * 4)
	case "sort":
		return int(units * 4)
	case "mandelbrot":
		return int(units * s.N * s.N / 16)
	}
	return 0
}
func (s Spec) Units() uint64 {
	if s.Kind == "mandelbrot" {
		return 16
	}
	return s.N
}
func (s Spec) Compute(ctx context.Context, first, last uint64) (Value, error) {
	if !s.Valid() || first == 0 || first > last || last > s.Units() {
		return Value{}, errors.New("invalid range or workload")
	}
	if err := ctx.Err(); err != nil {
		return Value{}, err
	}
	var out Value
	if s.Kind == "" {
		v, e := Squares(ctx, first, last)
		return Value{Sum: v}, e
	}
	n := int(s.N)
	seed := uint64(s.Seed) << 32
	switch s.Kind {
	case "matrix":
		// Matrices are reproducible functions of row and column coordinates.
		out.Data = make([]byte, 0, s.Length(last-first+1))
		for row := int(first) - 1; row < int(last); row++ {
			if ctx.Err() != nil {
				return Value{}, ctx.Err()
			}
			for col := range n {
				var v uint32
				for k := range n {
					a := random(seed+uint64(row*n+k)) % 101
					b := random(seed+uint64(n*n+k*n+col)) % 101
					v += a * b
				}
				out.Data = le.AppendUint32(out.Data, v)
			}
		}
	case "pi", "integrate":
		for i := first - 1; i < last; i++ {
			if i%2048 == 0 && ctx.Err() != nil {
				return Value{}, ctx.Err()
			}
			if s.Kind == "pi" {
				x, y := float64(random(seed+2*i))/4294967296, float64(random(seed+2*i+1))/4294967296
				if x*x+y*y <= 1 {
					out.Sum++
				}
			} else {
				x := (float64(i) + .5) / float64(n)
				out.Sum += uint64(math.Round(1e10 * 4 / (1 + x*x)))
			}
		}
	case "sort":
		list := make([]uint32, last-first+1)
		for i := range list {
			list[i] = random(seed + first - 1 + uint64(i))
		}
		slices.Sort(list)
		for _, v := range list {
			out.Data = le.AppendUint32(out.Data, v)
		}
	case "mandelbrot":
		side := n / 4
		for tile := int(first) - 1; tile < int(last); tile++ {
			for row := range side {
				if ctx.Err() != nil {
					return Value{}, ctx.Err()
				}
				for col := range side {
					a := 3*float64(tile%4*side+col)/float64(n) - 2.15
					b := 3*float64(tile/4*side+row)/float64(n) - 1.5
					x, y := 0., 0.
					var i byte
					for uint32(i) < s.Iterations && x*x+y*y <= 4 {
						x, y = x*x-y*y+a, 2*x*y+b
						i++
					}
					out.Data = append(out.Data, i)
				}
			}
		}
	}
	return out, ctx.Err()
}
func (s Spec) Sequential(ctx context.Context) (Value, error) { return s.Compute(ctx, 1, s.Units()) }
func merge(x, y []byte) []byte {
	out := make([]byte, 0, len(x)+len(y))
	for len(x) > 0 && len(y) > 0 {
		if le.Uint32(x) <= le.Uint32(y) {
			out = append(out, x[:4]...)
			x = x[4:]
		} else {
			out = append(out, y[:4]...)
			y = y[4:]
		}
	}
	out = append(out, x...)
	return append(out, y...)
}
func (s Spec) Combine(parts []Value) Value {
	var v Value
	for _, p := range parts {
		v.Sum += p.Sum
		if s.Kind != "sort" {
			v.Data = append(v.Data, p.Data...)
		}
	}
	if s.Kind == "sort" {
		for len(parts) > 1 {
			next := []Value{}
			for i := 0; i < len(parts); i += 2 {
				if i+1 < len(parts) {
					next = append(next, Value{Data: merge(parts[i].Data, parts[i+1].Data)})
				} else {
					next = append(next, parts[i])
				}
			}
			parts = next
		}
		v.Data = parts[0].Data
	}
	return v
}
func (v Value) Equal(y Value) bool { return v.Sum == y.Sum && bytes.Equal(v.Data, y.Data) }
func (s Spec) Describe(v Value) string {
	switch s.Kind {
	case "pi":
		return fmt.Sprintf("π ≈ %.9f", 4*float64(v.Sum)/float64(s.N))
	case "integrate":
		return fmt.Sprintf("∫ ≈ %.10f", float64(v.Sum)/1e10/float64(s.N))
	case "matrix":
		return fmt.Sprintf("%d × %d · C[0,0] = %d", s.N, s.N, le.Uint32(v.Data))
	case "sort":
		return fmt.Sprintf("%d sorted · %d … %d", s.N, le.Uint32(v.Data), le.Uint32(v.Data[len(v.Data)-4:]))
	case "mandelbrot":
		return fmt.Sprintf("%d × %d pixels", s.N, s.N)
	}
	return fmt.Sprint(v.Sum)
}
