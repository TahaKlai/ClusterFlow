package research

import (
	"math"
	"testing"
)

func TestMeasures(t *testing.T) {
	if jain([]float64{3, 3, 3}) != 1 || math.Abs(jain([]float64{2, 0})-.5) > 1e-9 {
		t.Fatal("Jain")
	}
	if percentile([]float64{3, 2, 4, 1}, .95) != 4 {
		t.Fatal("nearest rank")
	}
	r := Row{Slots: 4, TotalMS: 25, Latencies: []float64{5, 10, 15, 25}}
	r.summary(50)
	if r.Speedup != 2 || r.Efficiency != .5 || r.JobsSec != 160 || r.P50 != 10 {
		t.Fatal(r)
	}
	if (Config{Workers: 9, Reps: 4, Mode: "all", Profile: "equal", Scenario: "mixed"}).Valid() {
		t.Fatal("unsafe worker count")
	}
}
