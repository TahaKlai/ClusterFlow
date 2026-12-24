package cluster

import (
	pb "github.com/TahaKlai/ClusterFlow/proto"
	"testing"
	"time"
)

func multi(t *testing.T, s *Server, id string, c uint32) *node {
	w, e := s.register(&pb.Registration{Id: id, Capacity: c, Pid: 1, Slots: true})
	if e != nil {
		t.Fatal(e)
	}
	return w
}
func TestIndependentSlots(t *testing.T) {
	s := fixture(t)
	s.cfg.Limit = 3
	w := multi(t, s, "a", 2)
	one, _ := s.submit(4, 1, false)
	two, _ := s.submit(5, 2, false)
	if w.free() != 0 || len(w.Tasks) != 2 || two.Parts[1].State != Queued {
		t.Fatal(w.Worker)
	}
	if !s.Cancel(one.ID) || w.State != Running || w.free() != 1 || two.Parts[0].State != Running {
		t.Fatal(w.Worker)
	}
	s.tick(time.Now())
	two.Parts[0].Until = time.Now()
	s.tick(time.Now())
	if two.Parts[1].State != Running || two.Parts[0].State != Retry {
		t.Fatal(two)
	}
}
func TestMultipleInterrupted(t *testing.T) {
	s := fixture(t)
	w := multi(t, s, "a", 3)
	j, _ := s.submit(9, 3, false)
	b := multi(t, s, "b", 3)
	w.LastSeen = time.Now().Add(-time.Minute)
	s.tick(time.Now())
	s.tick(j.Parts[2].Until.Add(time.Millisecond))
	if len(b.Tasks) != 3 {
		t.Fatal(b.Worker)
	}
	for _, p := range j.Parts {
		if p.Worker != "b" || p.Attempt != 2 || s.accept(w, &pb.Result{Id: p.Task, Attempt: 1}) {
			t.Fatal(p)
		}
	}
}
