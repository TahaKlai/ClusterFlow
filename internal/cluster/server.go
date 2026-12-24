package cluster

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/TahaKlai/ClusterFlow/internal/workloads"
	pb "github.com/TahaKlai/ClusterFlow/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Server struct {
	pb.UnimplementedCoordinatorServer
	mu       sync.Mutex
	nodes    []*node
	cursor   int
	sequence uint64
}
type Worker struct {
	ID       string
	PID      int64
	Capacity uint32
	Busy     bool
}
type node struct {
	Worker
	inbox chan assignment
}
type assignment struct {
	task *pb.Task
	done chan Part
}
type Part struct {
	Worker                 string
	PID                    int64
	Task, First, Last, Sum uint64
	Error                  string
}
type Report struct {
	Parts    []Part
	Sum      uint64
	Verified bool
}

func (s *Server) Workers() []Worker {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Worker, 0, len(s.nodes))
	for _, n := range s.nodes {
		out = append(out, n.Worker)
	}
	return out
}

func (s *Server) Join(stream grpc.BidiStreamingServer[pb.Event, pb.Task]) error {
	event, err := stream.Recv()
	if err != nil {
		return err
	}
	h := event.GetHello()
	if h == nil || len(h.Id) == 0 || len(h.Id) > 64 || h.Capacity != 1 || h.Pid <= 0 {
		return status.Error(codes.InvalidArgument, "invalid registration")
	}
	n := &node{Worker: Worker{ID: h.Id, PID: h.Pid, Capacity: 1}, inbox: make(chan assignment, 1)}
	s.mu.Lock()
	for _, other := range s.nodes {
		if other.ID == n.ID {
			s.mu.Unlock()
			return status.Error(codes.AlreadyExists, "duplicate worker")
		}
	}
	if len(s.nodes) >= 32 {
		s.mu.Unlock()
		return status.Error(codes.ResourceExhausted, "cluster full")
	}
	s.nodes = append(s.nodes, n)
	s.mu.Unlock()
	slog.Info("joined", "worker", n.ID, "pid", n.PID)
	var active *assignment
	defer func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		for i, v := range s.nodes {
			if v == n {
				s.nodes = append(s.nodes[:i], s.nodes[i+1:]...)
				break
			}
		}
		if active == nil {
			select {
			case a := <-n.inbox:
				active = &a
			default:
			}
		}
		if active != nil {
			active.done <- Part{Worker: n.ID, Error: "worker disconnected or invalid result"}
		}
		slog.Info("left", "worker", n.ID)
	}()
	for {
		select {
		case <-stream.Context().Done():
			return stream.Context().Err()
		case a := <-n.inbox:
			active = &a
			t := a.task
			if err := stream.Send(t); err != nil {
				return err
			}
			event, err := stream.Recv()
			if err != nil {
				return err
			}
			r := event.GetResult()
			if r == nil || r.Id != t.Id || r.Sum != workloads.Reference(t.Last)-workloads.Reference(t.First-1) {
				return status.Error(codes.DataLoss, "incorrect result")
			}
			s.mu.Lock()
			n.Busy = false
			s.mu.Unlock()
			a.done <- Part{n.ID, n.PID, t.Id, t.First, t.Last, r.Sum, ""}
			active = nil
		}
	}
}

var ErrBusy = errors.New("insufficient idle workers")
var ErrInput = errors.New("require 1 <= parts <= min(n,32), n <= 2000000")

func (s *Server) Run(ctx context.Context, n, parts uint64) (Report, error) {
	var out Report
	if parts == 0 || parts > 32 || n < parts || n > workloads.MaxN {
		return out, ErrInput
	}
	if err := ctx.Err(); err != nil {
		return out, err
	}
	done := make(chan Part, parts)
	s.mu.Lock()
	var chosen []*node
	for i := 0; i < len(s.nodes) && len(chosen) < int(parts); i++ {
		idx := (s.cursor + i) % len(s.nodes)
		if node := s.nodes[idx]; !node.Busy {
			chosen = append(chosen, node)
			if len(chosen) == int(parts) {
				s.cursor = (idx + 1) % len(s.nodes)
				break
			}
		}
	}
	if len(chosen) < int(parts) {
		s.mu.Unlock()
		return out, ErrBusy
	}
	for i, node := range chosen {
		node.Busy = true
		s.sequence++
		t := &pb.Task{Id: s.sequence, First: uint64(i)*n/parts + 1, Last: uint64(i+1) * n / parts}
		node.inbox <- assignment{t, done}
		slog.Info("assigned", "task", t.Id, "worker", node.ID, "reason", "round robin: idle slot")
	}
	s.mu.Unlock()
	for range chosen {
		select {
		case p := <-done:
			if p.Error != "" {
				return out, fmt.Errorf("%s: %s", p.Worker, p.Error)
			}
			out.Parts = append(out.Parts, p)
			out.Sum += p.Sum
		case <-ctx.Done():
			return out, ctx.Err()
		}
	}
	out.Verified = out.Sum == workloads.Reference(n)
	if !out.Verified {
		return out, errors.New("aggregate mismatch")
	}
	return out, nil
}
