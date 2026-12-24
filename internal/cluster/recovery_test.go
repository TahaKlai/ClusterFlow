package cluster

import (
	"context"
	"errors"
	"testing"
	"time"

	pb "github.com/TahaKlai/ClusterFlow/proto"
)

func fixture(t *testing.T) *Server {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	cfg := DefaultConfig()
	cfg.Limit = 1
	cfg.Retries = 1
	return New(ctx, cfg)
}
func add(t *testing.T, s *Server, id string) *node {
	w, e := s.register(&pb.Registration{Id: id, Pid: 1, Capacity: 1})
	if e != nil {
		t.Fatal(e)
	}
	return w
}
func TestHeartbeatReassignment(t *testing.T) {
	s := fixture(t)
	a := add(t, s, "a")
	b := add(t, s, "b")
	j, e := s.submit(2, 1, false)
	if e != nil {
		t.Fatal(e)
	}
	task := <-a.inbox
	a.LastSeen = time.Now().Add(-2 * time.Second)
	s.tick(time.Now())
	if a.State != Offline || j.Parts[0].State != Retry {
		t.Fatal(j)
	}
	s.tick(j.Parts[0].Until)
	r := &pb.Result{Id: task.Id, Attempt: 1, Sum: 5}
	if b.part == nil || s.accept(a, r) || s.accept(b, r) {
		t.Fatal("stale attempt")
	}
	r.Attempt = 2
	if !s.accept(b, r) || s.accept(b, r) || j.Sum != 5 || !j.Verified {
		t.Fatal(j)
	}
	add(t, s, "a")
}
func TestLimits(t *testing.T) {
	s := fixture(t)
	j, _ := s.submit(10, 1, false)
	if _, e := s.Submit(1, 1); !errors.Is(e, ErrBusy) {
		t.Fatal(e)
	}
	if !s.Cancel(j.ID) || s.Cancel(j.ID) || j.State != Canceled {
		t.Fatal(j)
	}
	j, _ = s.submit(10, 1, false)
	s.tick(j.Deadline)
	if j.State != TimedOut {
		t.Fatal(j)
	}
	w := add(t, s, "a")
	j, _ = s.submit(10, 1, false)
	if !s.Cancel(j.ID) || w.State != Offline {
		t.Fatal(j)
	}
}
func TestLeaseExhaustion(t *testing.T) {
	s := fixture(t)
	w := add(t, s, "a")
	j, _ := s.submit(5, 1, false)
	for i := range 2 {
		w.part.Until = time.Now()
		s.tick(time.Now())
		if i == 0 {
			w = add(t, s, "b")
			s.tick(j.Parts[0].Until)
		}
	}
	if j.State != Dead || j.Parts[0].Attempt != 2 {
		t.Fatal(j)
	}
}
