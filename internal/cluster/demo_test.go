package cluster

import (
	pb "github.com/TahaKlai/ClusterFlow/proto"
	"testing"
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
