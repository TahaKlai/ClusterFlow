package cluster

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func Setting(key string, def, min, max int) int {
	raw := os.Getenv("CF_" + key)
	if raw == "" {
		return def
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < min || v > max {
		panic(fmt.Sprintf("CF_%s must be between %d and %d", key, min, max))
	}
	return v
}
func Millis(key string, def int) time.Duration {
	return time.Duration(Setting(key, def, 20, 600000)) * time.Millisecond
}
func Environment() Config {
	return Config{Millis("EXPIRY_MS", 1500), Millis("LEASE_MS", 5000), Millis("BACKOFF_MS", 100), Millis("TIMEOUT_MS", 30000), Setting("RETRIES", 3, 0, 10), Setting("QUEUE", 128, 1, 512)}
}
