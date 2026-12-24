package cluster

import (
	"context"
	"github.com/TahaKlai/ClusterFlow/internal/workloads"
	pb "github.com/TahaKlai/ClusterFlow/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"net"
	"testing"
	"time"
)

func TestDistributedKernels(t *testing.T) {
	t.Setenv("CF_CAPACITY", "3")
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	s := New(ctx, DefaultConfig())
	g := grpc.NewServer()
	defer g.Stop()
	pb.RegisterCoordinatorServer(g, s)
	go g.Serve(l)
	conn, e := grpc.NewClient(l.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	for _, id := range []string{"alpha", "beta"} {
		go ServeWorker(ctx, pb.NewCoordinatorClient(conn), id)
	}
	waitCount(t, s, 2)
	// A result hold makes simultaneous running slots observable even on fast hosts.
	render, err := s.Launch(Request{Spec: workloads.Spec{Kind: "mandelbrot", N: 64, Iterations: 32}, Parts: 16, Visual: true})
	if err != nil {
		t.Fatal(err)
	}
	for {
		s.mu.Lock()
		started := 0
		for _, p := range render.Parts {
			if p.Started && p.State == Running {
				started++
			}
		}
		s.mu.Unlock()
		if started == 6 {
			break
		}
		if ctx.Err() != nil {
			t.Fatal("expected six live assignments across two workers")
		}
		time.Sleep(time.Millisecond)
	}
	if !s.Cancel(render.ID) {
		t.Fatal("render cancellation failed")
	}
	for _, w := range s.Workers() {
		if w.State != Idle || len(w.Tasks) != 0 {
			t.Fatal(w)
		}
	}
	if !s.Configure("weighted", "alpha", 2, 4) || s.Configure("weighted", "beta", 4, 1) {
		t.Fatal("runtime limits")
	}
	for _, kind := range []string{"matrix", "pi", "integrate", "sort", "mandelbrot"} {
		j, e := s.Launch(Request{Spec: workloads.Spec{Kind: kind, N: 128, Seed: 42, Iterations: 80}, Parts: 16})
		if e != nil {
			t.Fatal(e)
		}
		select {
		case <-j.Done():
			if !j.Verified || j.SequentialNS <= 0 {
				t.Fatal(kind, j.State, j.Verified, j.SequentialNS, j.Result)
			}
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
}
func TestPriorityAndAging(t *testing.T) {
	s := fixture(t)
	s.cfg.Limit = 5
	s.Configure("priority", "", 0, 0)
	low, _ := s.submit(1, 1, false)
	high, _ := s.submit(1, 1, false)
	high.Priority = 5
	w := multi(t, s, "a", 1)
	s.tick(time.Now())
	if w.job != high {
		t.Fatal("priority ignored")
	}
	s.Cancel(high.ID)
	low.Created = time.Now().Add(-14 * time.Second)
	next, _ := s.Launch(Request{Spec: workloads.Spec{N: 1}, Parts: 1, Priority: 5})
	if w.job != low || next.State != Queued {
		t.Fatal("old job starved")
	}
}
