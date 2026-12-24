package cluster

import (
	pb "github.com/TahaKlai/ClusterFlow/proto"
	"slices"
)

type assignment struct {
	j *Job
	p *Part
}

func (w *node) free() int {
	if w.State == Offline || w.State == Suspect || len(w.inbox) >= cap(w.inbox)-8 {
		return 0
	}
	for _, a := range w.slots {
		if a.j.Demonstration {
			return 0
		}
	}
	return int(w.Capacity) - len(w.slots)
}
func (w *node) refresh() {
	// Publish a fresh immutable slice. Task remains the first slot for legacy clients.
	w.Tasks = make([]uint64, 0, len(w.slots))
	for id := range w.slots {
		w.Tasks = append(w.Tasks, id)
	}
	slices.Sort(w.Tasks)
	w.Task = 0
	w.Busy = len(w.Tasks) > 0
	if w.Busy {
		w.Task = w.Tasks[0]
	}
	a := w.slots[w.Task]
	w.job = a.j
	w.part = a.p
	if w.State == Suspect || w.State == Offline {
		return
	}
	w.State = Idle
	if w.Busy {
		w.State = Running
	}
}
func (s *Server) withdraw(w *node, a assignment) {
	if !w.multi {
		s.drop(w)
		return
	}
	delete(w.slots, a.p.Task)
	w.refresh()
	if w.State != Suspect {
		w.inbox <- &pb.Task{Id: a.p.Task, Attempt: a.p.Attempt, Cancel: true}
	}
}
