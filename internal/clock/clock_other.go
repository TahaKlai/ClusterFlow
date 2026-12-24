//go:build !windows

package clock

import "time"

var origin = time.Now()

func Now() int64 { return time.Since(origin).Nanoseconds() }
