package cluster

import (
	"context"
	"errors"
	"github.com/TahaKlai/ClusterFlow/internal/workloads"
	pb "github.com/TahaKlai/ClusterFlow/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"net"
	"sync"
	"testing"
	"time"
)

func waitCount(t *testing.T, s *Server, count int) {
	t.Helper()
	end := time.Now().Add(5 * time.Second)
	for len(s.Workers()) != count {
		if time.Now().After(end) {
			t.Fatalf("expected %d workers, got %v", count, s.Workers())
		}
		time.Sleep(time.Millisecond)
	}
}
func TestNetwork(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := New(t.Context(), DefaultConfig())
	g := grpc.NewServer()
	defer g.Stop()
	pb.RegisterCoordinatorServer(g, s)
	go g.Serve(l)
	c, err := grpc.NewClient(l.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if _, err := s.Run(ctx, 10, 1); !errors.Is(err, ErrBusy) {
		t.Fatal(err)
	}
	if _, err := s.Run(ctx, 1, 2); !errors.Is(err, ErrInput) {
		t.Fatal(err)
	}
	for i, id := range []string{"a", "b", "c"} {
		go ServeWorker(ctx, pb.NewCoordinatorClient(c), id)
		waitCount(t, s, i+1)
	}
	for _, id := range []string{"a", "b", "c", "a"} {
		r, err := s.Run(ctx, 13, 1)
		if err != nil || r.Parts[0].Worker != id {
			t.Fatal(r, err)
		}
	}
	r, err := s.Run(ctx, 10001, 3)
	if err != nil || !r.Verified || r.Sum != workloads.Reference(10001) || len(r.Parts) != 3 {
		t.Fatal(r, err)
	}
	var wg sync.WaitGroup
	for range 25 {
		wg.Go(func() {
			r, err := s.Run(ctx, 10000, 1)
			if errors.Is(err, ErrBusy) {
				return
			}
			if err != nil || !r.Verified {
				t.Error(r, err)
			}
		})
	}
	wg.Wait()
	cancel()
	waitCount(t, s, 0)
}
