package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/TahaKlai/ClusterFlow/internal/research"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	counts := flag.String("workers", "2", "comma-separated worker counts")
	profiles := flag.String("profiles", "varied", "equal,varied")
	cases := flag.String("cases", "small", "scenario list")
	reps := flag.Int("reps", 3, "timed repetitions")
	mode := flag.String("mode", "all", "worker policy")
	flag.Parse()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	var rows []research.Row
	for _, n := range strings.Split(*counts, ",") {
		workers, _ := strconv.Atoi(n)
		for _, profile := range strings.Split(*profiles, ",") {
			for _, scenario := range strings.Split(*cases, ",") {
				if workers == 1 && (profile == "varied" || scenario == "failure") {
					continue
				}
				c := research.Config{Workers: workers, Profile: profile, Scenario: scenario, Reps: *reps, Mode: *mode}
				t := time.Now()
				e := research.Run(ctx, c, func(r research.Row) { rows = append(rows, r) })
				if e != nil {
					fmt.Fprintln(os.Stderr, e)
					os.Exit(1)
				}
				fmt.Fprintln(os.Stderr, c, time.Since(t))
			}
		}
	}
	if err := json.NewEncoder(os.Stdout).Encode(rows); err != nil {
		panic(err)
	}
}
