package cluster

import (
	"context"
	"crypto/subtle"
	pb "github.com/TahaKlai/ClusterFlow/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"log/slog"
	"time"
)

func (s *Server) register(h *pb.Registration) (*node, error) {
	if h == nil || len(h.Id) == 0 || len(h.Id) > 64 || h.Capacity < 1 || h.Capacity > 8 || h.Weight > 16 || h.Pid <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid registration")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, n := range s.nodes {
		if h.Id == n.ID {
			return nil, status.Error(codes.AlreadyExists, "duplicate worker")
		}
	}
	if len(s.nodes) >= 32 {
		return nil, status.Error(codes.ResourceExhausted, "cluster full")
	}
	w := &node{Worker: Worker{Tasks: []uint64{}, Registered: time.Now(), ID: h.Id, PID: h.Pid, Capacity: h.Capacity, MaxCapacity: h.Capacity, Weight: max(1, h.Weight), State: Idle, LastSeen: time.Now()}, multi: h.Slots || h.Capacity > 1, slots: make(map[uint64]assignment), inbox: make(chan *pb.Task, 24), interrupt: make(chan struct{}), stop: make(chan struct{})}
	s.nodes = append(s.nodes, w)
	slog.Info("joined", "worker", w.ID, "pid", w.PID)
	return w, nil
}
func (s *Server) receive(w *node, e *pb.Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if w.State == Offline || w.State == Suspect {
		return
	}
	if time.Since(w.LastSeen) >= s.cfg.Expiry {
		s.expire(w, "heartbeat_expired")
		return
	}
	switch {
	case e.GetHeartbeat():
		w.LastSeen = time.Now()
	case e.GetLeaving():
		s.expire(w, "graceful_exit")
	case e.GetResult() != nil:
		if s.accept(w, e.GetResult()) {
			s.tick(time.Now())
		}
	case e.GetStarted() != 0:
		a, ok := w.slots[e.GetStarted()]
		if ok && !a.p.Started {
			a.p.Started = true
			s.record(a.j, a.p, "computing")
			if a.j.fault && a.p.Attempt == 1 {
				s.record(a.j, a.p, "injected_disconnect")
				w.State = Suspect
				close(w.interrupt)
			}
		}
	}
}
func (s *Server) Join(stream grpc.BidiStreamingServer[pb.Event, pb.Task]) error {
	if s.Token != "" {
		keys := metadata.ValueFromIncomingContext(stream.Context(), "authorization")
		if len(keys) != 1 || subtle.ConstantTimeCompare([]byte(keys[0]), []byte("Bearer "+s.Token)) != 1 {
			return status.Error(codes.Unauthenticated, "invalid worker credentials")
		}
	}
	events := make(chan *pb.Event)
	go func() {
		defer close(events)
		for {
			e, err := stream.Recv()
			if err != nil {
				return
			}
			select {
			case events <- e:
			case <-stream.Context().Done():
				return
			}
		}
	}()
	var hello *pb.Event
	select {
	case hello = <-events:
	case <-time.After(3 * time.Second):
		return status.Error(codes.DeadlineExceeded, "registration timeout")
	}
	w, err := s.register(hello.GetHello())
	if err != nil {
		return err
	}
	defer func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if w.State != Offline {
			w.State = Suspect
		}
	}()
	for {
		select {
		case <-w.interrupt:
			return status.Error(codes.Unavailable, "controlled interruption")
		case <-w.stop:
			return nil
		case <-stream.Context().Done():
			return context.Canceled
		case e, ok := <-events:
			if !ok {
				return nil
			}
			s.receive(w, e)
		case task := <-w.inbox:
			if err := stream.Send(task); err != nil {
				return err
			}
		}
	}
}
