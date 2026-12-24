package cluster

import (
	pb "github.com/TahaKlai/ClusterFlow/proto"
	"testing"
	"time"
)

func TestInterruptOnlyConfirmedFirstDemoAttempt(t *testing.T) {
	s := fixture(t)
	a := add(t, s, "a")
	if _, e := s.Demonstrate(); e == nil {
		t.Fatal("no spare")
	}
	add(t, s, "b")
	id, e := s.Demonstrate()
	if e != nil {
		t.Fatal(e)
	}
	if s.Interrupt(id) {
		t.Fatal("not started")
	}
	s.receive(a, &pb.Event{Body: &pb.Event_Started{Started: a.Task}})
	if s.Interrupt("unrelated") || !s.Interrupt(id) || s.Interrupt(id) || a.State != Suspect {
		t.Fatal("interrupt guard")
	}
}
func TestThroughputWindow(t *testing.T) {
	s := fixture(t)
	s.started = time.Unix(100, 0)
	for range 200 {
		s.count(101)
	}
	s.count(102)
	a := s.throughput(time.Unix(102, 0))
	if len(a) != 1 || a[0] != 200 {
		t.Fatal(a)
	}
	s.count(162)
	a = s.throughput(time.Unix(163, 0))
	if len(a) != 60 || a[59] != 1 || a[0] != 0 {
		t.Fatal(a)
	}
}
