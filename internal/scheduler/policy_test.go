package scheduler

import (
	"testing"
	"time"
)

func TestPolicies(t *testing.T) {
	nodes := []Candidate{{"a", 2, 2, 1, 1}, {"b", 4, 3, 3, 2}}
	for mode, want := range map[string]int{Round: 0, Least: 0, Resource: 1, Priority: 0, Weighted: 1} {
		p := Policy{Mode: mode}
		if got, _ := p.Pick(nodes); got != want {
			t.Fatal(mode, got)
		}
	}
	p := Policy{Mode: Weighted}
	a := 0
	for range 100 {
		if i, _ := p.Pick(nodes); i == 0 {
			a++
		}
	}
	if a != 25 {
		t.Fatal(a)
	}
	nodes[0].Rate = 7
	p.Mode = Resource
	if i, _ := p.Pick(nodes); i != 0 {
		t.Fatal(i)
	}
	now := time.Now()
	if Age(0, now.Add(-12*time.Second), now) <= Age(5, now, now) {
		t.Fatal("aging")
	}
}
