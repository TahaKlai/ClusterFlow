package cluster

import (
	"context"
	"crypto/rand"
	"net"
	"path/filepath"
	"testing"
	"time"

	pb "github.com/TahaKlai/ClusterFlow/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestRestartPartialJob(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	start := func() (*Server, *Store) {
		s := fixture(t)
		db, e := Open(path)
		if e != nil {
			t.Fatal(e)
		}
		if e = s.Restore(db); e != nil {
			t.Fatal(e)
		}
		return s, db
	}
	s, db := start()
	a := add(t, s, "a")
	add(t, s, "b")
	j, e := s.submit(2, 2, false)
	if e != nil {
		t.Fatal(e)
	}
	if !s.accept(a, &pb.Result{Id: j.Parts[0].Task, Attempt: 1, Sum: 1}) {
		t.Fatal("partial result")
	}
	if e = db.Close(); e != nil {
		t.Fatal(e)
	}
	s, db = start()
	w := add(t, s, "c")
	restored := s.jobs[0]
	s.tick(restored.Parts[1].Until)
	if restored.ID != j.ID || w.part == nil || w.part.Attempt != 2 || restored.Sum != 1 {
		t.Fatal(restored)
	}
	if !s.accept(w, &pb.Result{Id: j.Parts[1].Task, Attempt: 2, Sum: 4}) {
		t.Fatal("replacement")
	}
	db.Close()
	s, db = start()
	defer db.Close()
	if !s.jobs[0].Verified || s.jobs[0].Sum != 5 {
		t.Fatal(s.jobs[0])
	}
	rows, e := db.History(t.Context(), "completed", j.ID, 0)
	if e != nil || len(rows) != 1 {
		t.Fatal(e, len(rows))
	}
}
func TestWorkerCredentialsAndReconnect(t *testing.T) {
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	s := New(t.Context(), DefaultConfig())
	s.Token = rand.Text()
	g := grpc.NewServer()
	defer g.Stop()
	pb.RegisterCoordinatorServer(g, s)
	go g.Serve(l)
	c, e := grpc.NewClient(l.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	client := pb.NewCoordinatorClient(c)
	ctx, stop := context.WithTimeout(t.Context(), 10*time.Second)
	defer stop()
	stream, e := client.Join(ctx)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = stream.Recv(); status.Code(e) != codes.Unauthenticated {
		t.Fatal(e)
	}
	for range 2 {
		session, cancel := context.WithCancel(metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+s.Token))
		go ServeWorker(session, client, "same")
		waitCount(t, s, 1)
		cancel()
		waitCount(t, s, 0)
	}
}
