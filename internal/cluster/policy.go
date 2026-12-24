package cluster

import (
	"github.com/TahaKlai/ClusterFlow/internal/clock"
	"github.com/TahaKlai/ClusterFlow/internal/scheduler"
	"time"
)

type sample struct {
	n    int
	rate float64
}

func (s *Server) Configure(mode, id string, capacity, weight int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !scheduler.Valid(mode) {
		return false
	}
	if id != "" {
		var found bool
		for _, w := range s.nodes {
			if w.ID == id {
				if capacity < 1 || capacity > int(w.MaxCapacity) || capacity < len(w.slots) || weight < 1 || weight > 16 {
					return false
				}
				w.Capacity = uint32(capacity)
				w.Weight = uint32(weight)
				found = true
			}
		}
		if !found {
			return false
		}
	}
	s.policy = scheduler.Policy{Mode: mode}
	return true
}
func (s *Server) pick(j *Job, now time.Time) (*node, scheduler.Decision) {
	start := clock.Now()
	candidates := make([]scheduler.Candidate, len(s.nodes))
	for i, w := range s.nodes {
		c := scheduler.Candidate{ID: w.ID, Free: w.free(), Capacity: int(w.Capacity), Weight: int(w.Weight)}
		if j.Kind != "" && !w.multi {
			c.Free = 0
		}
		if stat := w.speed[j.Kind]; stat.n >= 3 {
			c.Rate = stat.rate
		}
		candidates[i] = c
	}
	idx, d := s.policy.Pick(candidates)
	if idx < 0 {
		return nil, d
	}
	d.Priority = j.Priority
	if d.Strategy == scheduler.Priority {
		d.Priority = scheduler.Age(j.Priority, j.Created, now)
	}
	d.OverheadNS = (clock.Now() - start)
	return s.nodes[idx], d
}
func (w *node) observe(j *Job, p *Part, ns uint64) {
	if ns == 0 || j.Demonstration || j.Visual || j.fault {
		return
	}
	if w.speed == nil {
		w.speed = map[string]sample{}
	}
	r := float64(p.Last-p.First+1) / float64(ns)
	stat := w.speed[j.Kind]
	if stat.n > 0 {
		r = .75*stat.rate + .25*r
	}
	w.speed[j.Kind] = sample{stat.n + 1, r}
}
