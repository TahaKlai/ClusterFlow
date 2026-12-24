// Package clock measures elapsed intervals independently of the wall clock.
package clock

import (
	"syscall"
	"unsafe"
)

var kernel = syscall.NewLazyDLL("kernel32.dll")
var counter = kernel.NewProc("QueryPerformanceCounter")

func read(p *syscall.LazyProc) int64 {
	var v int64
	ok, _, e := p.Call(uintptr(unsafe.Pointer(&v)))
	if ok == 0 {
		panic(e)
	}
	return v
}

var hz = read(kernel.NewProc("QueryPerformanceFrequency"))

func Now() int64 {
	ticks := read(counter)
	return ticks/hz*1e9 + ticks%hz*1e9/hz
}
