// Package scheduler separates non-preemptive job priority from worker placement.
// A Policy belongs to one coordinator and is called under its registry lock.
package scheduler

import (
	"math"
	"time"
)

const (
	Round    = "round_robin"
	Weighted = "weighted"
	Least    = "least_loaded"
	Resource = "resource"
	Priority = "priority"
)

type Candidate struct {
	ID                     string
	Capacity, Free, Weight int
	Rate                   float64
}
type Decision struct {
	Strategy, Reason string
	Free             int
	Score            float64
	OverheadNS       int64
	Priority         int
}
type Policy struct {
	Mode    string
	cursor  int
	credits map[string]int
}

func Valid(mode string) bool {
	return mode == Round || mode == Weighted || mode == Least || mode == Resource || mode == Priority
}
func (p *Policy) Name() string {
	if p.Mode == "" {
		return Round
	}
	return p.Mode
}
func Age(priority int, created, now time.Time) int {
	return priority + int(now.Sub(created)/(2*time.Second))
}
func (p *Policy) Pick(nodes []Candidate) (int, Decision) {
	mode := p.Name()
	d := Decision{Strategy: mode, Score: -math.MaxFloat64}
	if p.credits == nil {
		p.credits = map[string]int{}
	}
	best, total := -1, 0
	mean, k := 0., 0
	for _, n := range nodes {
		if n.Free > 0 && n.Rate > 0 {
			mean += n.Rate
			k++
		}
	}
	if k > 0 {
		mean /= float64(k)
	}
	for i := range nodes {
		idx := (p.cursor + i) % len(nodes)
		n := nodes[idx]
		if n.Free <= 0 {
			continue
		}
		score := float64(-i)
		why := "cyclic distance (negated)"
		switch mode {
		case Weighted:
			p.credits[n.ID] += n.Weight
			total += n.Weight
			score = float64(p.credits[n.ID])
			why = "smooth weighted credit before debit"
		case Least, Priority:
			score = float64(n.Free) / float64(n.Capacity)
			why = "fraction of capacity free"
		case Resource:
			score = float64(n.Free)
			why = "free slots, cold start"
			if mean > 0 && n.Rate > 0 {
				score *= n.Rate / mean
				why = "free slots × relative measured rate"
			}
		}
		if score > d.Score {
			best = idx
			d.Reason = why
			d.Free = n.Free
			d.Score = score
		}
	}
	if best >= 0 {
		p.cursor = (best + 1) % len(nodes)
		if mode == Weighted {
			p.credits[nodes[best].ID] -= total
		}
	}
	return best, d
}
func (p *Policy) Forget(id string) { delete(p.credits, id) }
