package cluster

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	pb "github.com/TahaKlai/ClusterFlow/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestUpgradeSearchRetentionAndWriteFailure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	old, e := sql.Open("sqlite3", path)
	if e != nil {
		t.Fatal(e)
	}
	_, e = old.Exec(`CREATE TABLE jobs(id TEXT PRIMARY KEY,state TEXT NOT NULL,data BLOB NOT NULL);
 CREATE TABLE studies(data BLOB NOT NULL);
 INSERT INTO studies VALUES('kept');`)
	if e != nil {
		t.Fatal(e)
	}
	for i := range 31 {
		j := Job{ID: fmt.Sprint(i), State: Completed, N: uint64(100 - i), Parts: []Part{{Task: uint64(500 + i), Worker: fmt.Sprintf("node%d", i)}}}
		b, _ := json.Marshal(j)
		if _, e = old.Exec("INSERT INTO jobs VALUES(?,?,?)", j.ID, j.State, b); e != nil {
			t.Fatal(e)
		}
	}
	old.Close()
	db, e := Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	ctx := t.Context()
	for _, q := range []string{"NODE0", "500", ""} {
		rows, e := db.Search(ctx, "completed", "", 0, q, "Largest")
		var j Job
		if e != nil || len(rows) == 0 || json.Unmarshal(rows[0], &j) != nil || j.ID != "0" {
			t.Fatal(q, e)
		}
	}
	s := New(ctx, DefaultConfig())
	if e = s.Restore(db); e != nil {
		t.Fatal(e)
	}
	id, e := s.Submit(100, 1)
	if e != nil {
		t.Fatal(e)
	}
	n, e := s.Prune(db, 2)
	if e != nil || n != 29 {
		t.Fatal(n, e)
	}
	var artifact string
	if e = db.QueryRow("SELECT data FROM studies").Scan(&artifact); e != nil || artifact != "kept" {
		t.Fatal(e)
	}
	rows, e := db.History(ctx, "queued", id, 0)
	if e != nil || len(rows) != 1 {
		t.Fatal(e)
	}
	if _, e = db.Exec("PRAGMA query_only=ON"); e != nil {
		t.Fatal(e)
	}
	if _, e = s.Submit(100, 1); e == nil || !s.Failed() {
		t.Fatal("write failure acknowledged")
	}
}
func TestSimultaneousExpiryAndCancel(t *testing.T) {
	s := fixture(t)
	a, b := multi(t, s, "a", 2), multi(t, s, "b", 2)
	j, e := s.submit(40, 4, false)
	if e != nil {
		t.Fatal(e)
	}
	a.LastSeen = time.Now().Add(-time.Minute)
	b.LastSeen = a.LastSeen
	c := multi(t, s, "c", 4)
	s.tick(time.Now())
	s.tick(j.Parts[3].Until.Add(time.Millisecond))
	if len(c.Tasks) != 4 {
		t.Fatal(c.Tasks)
	}
	var successes atomic.Int32
	var group sync.WaitGroup
	for range 20 {
		group.Go(func() {
			if s.Cancel(j.ID) {
				successes.Add(1)
			}
		})
	}
	group.Wait()
	if successes.Load() != 1 || len(c.Tasks) > 0 {
		t.Fatal(successes.Load(), c.Tasks)
	}
}
func TestBoundedLoad(t *testing.T) {
	seconds, _ := strconv.Atoi(os.Getenv("CF_STRESS_SECONDS"))
	if seconds == 0 {
		t.Skip("set CF_STRESS_SECONDS between 1 and 120")
	}
	if seconds < 1 || seconds > 120 {
		t.Fatal(seconds)
	}
	start := time.Now()
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithTimeout(t.Context(), time.Duration(seconds+15)*time.Second)
	defer cancel()
	db, e := Open(filepath.Join(t.TempDir(), "load.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	cfg := DefaultConfig()
	cfg.Expiry = 600 * time.Millisecond
	s := New(ctx, cfg)
	if e = s.Restore(db); e != nil {
		t.Fatal(e)
	}
	l, e := net.Listen("tcp", "127.0.0.1:0")
	if e != nil {
		t.Fatal(e)
	}
	g := grpc.NewServer()
	defer g.Stop()
	pb.RegisterCoordinatorServer(g, s)
	go g.Serve(l)
	var clients sync.WaitGroup
	join := func(id string, session context.Context) {
		clients.Go(func() {
			conn, err := grpc.NewClient(l.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
			if err != nil {
				t.Error(err)
				return
			}
			defer conn.Close()
			Work(session, pb.NewCoordinatorClient(conn), id, 80*time.Millisecond, 1, false)
		})
	}
	for i := range 3 {
		join(fmt.Sprint(i), ctx)
	}
	waitCount(t, s, 3)
	for range 3 {
		burst, end := context.WithCancel(ctx)
		for i := range 8 {
			join(fmt.Sprint(100+i), burst)
		}
		waitCount(t, s, 11)
		end()
		waitCount(t, s, 3)
	}
	var mem runtime.MemStats
	sample := func() uint64 { runtime.GC(); runtime.ReadMemStats(&mem); return mem.HeapAlloc }
	initial := sample()
	peak := initial
	maxG := 0
	count := 0
	until := time.Now().Add(time.Duration(seconds) * time.Second)
	for time.Now().Before(until) {
		var group sync.WaitGroup
		for range 3 {
			group.Go(func() {
				j, err := s.submit(100000, 2, false)
				if err != nil {
					t.Error(err)
					return
				}
				select {
				case <-j.done:
					if !j.Verified {
						t.Error(j.State)
					}
				case <-ctx.Done():
					t.Error(ctx.Err())
				}
			})
		}
		group.Wait()
		count += 3
		runtime.ReadMemStats(&mem)
		peak = max(peak, mem.HeapAlloc)
		maxG = max(maxG, runtime.NumGoroutine())
		time.Sleep(200 * time.Millisecond)
	}
	waitCount(t, s, 3)
	size, e := db.Size(ctx)
	if e != nil {
		t.Fatal(e)
	}
	var persisted int
	if e = db.QueryRow("SELECT count(*) FROM jobs WHERE state='completed'").Scan(&persisted); e != nil || persisted != count {
		t.Fatal(persisted, e)
	}
	cancel()
	clients.Wait()
	g.Stop()
	db.Close()
	time.Sleep(300 * time.Millisecond)
	final := sample()
	after := runtime.NumGoroutine()
	t.Logf("elapsed=%v jobs=%d heapBytes(start/samplePeak/end)=%d/%d/%d goroutines=%d/%d/%d dbBytes=%d openDB=%d", time.Since(start), count, initial, peak, final, before, maxG, after, size, db.Stats().OpenConnections)
	if after > before+6 || db.Stats().OpenConnections != 0 || final > initial+32<<20 {
		t.Fatal("resource budget exceeded")
	}
}
