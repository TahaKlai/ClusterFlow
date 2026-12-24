package cluster

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"github.com/TahaKlai/ClusterFlow/internal/clock"
	"github.com/TahaKlai/ClusterFlow/internal/scheduler"
	"log/slog"

	"sort"
	"strconv"
	"sync"
	"time"

	"github.com/TahaKlai/ClusterFlow/internal/workloads"
	pb "github.com/TahaKlai/ClusterFlow/proto"
)

type State string

const (
	Queued    State = "queued"
	Running   State = "running"
	Retry     State = "backoff"
	Completed State = "completed"
	Dead      State = "dead_letter"
	Canceled  State = "canceled"
	TimedOut  State = "timed_out"
	Idle      State = "idle"
	Suspect   State = "suspect"
	Offline   State = "offline"
)

func (x State) terminal() bool { return x == Completed || x == Dead || x == Canceled || x == TimedOut }

type Config struct {
	Expiry, Lease, Backoff, Timeout time.Duration
	Retries, Limit                  int
}

func DefaultConfig() Config {
	return Config{1500 * time.Millisecond, 5 * time.Second, 100 * time.Millisecond, 30 * time.Second, 3, 128}
}

type Worker struct {
	ID                            string
	PID                           int64
	Capacity, MaxCapacity, Weight uint32
	Tasks                         []uint64
	Busy                          bool
	State                         State
	Registered                    time.Time
	LastSeen                      time.Time
	Task                          uint64
}
type node struct {
	speed map[string]sample
	Worker
	slots     map[uint64]assignment
	multi     bool
	inbox     chan *pb.Task
	interrupt chan struct{}
	stop      chan struct{}
	part      *Part
	job       *Job
}
type Record struct {
	Tick          int64               `json:"-"`
	Decision      *scheduler.Decision `json:",omitempty"`
	At            time.Time
	Task          uint64
	Attempt       uint32
	Worker, Event string
}
type Part struct {
	Data                   []byte `json:",omitempty"`
	decision               *scheduler.Decision
	Worker                 string
	PID                    int64
	Task, First, Last, Sum uint64
	State                  State
	Attempt                uint32
	Until                  time.Time
	Started                bool
}
type Report struct {
	Parts      []Part
	Sum        uint64
	Verified   bool
	SumDecimal string
}
type Job struct {
	Visual                      bool
	fault                       bool
	Kind                        string
	Priority                    int
	Seed, Iterations            uint32
	Result                      string
	SequentialNS, DistributedNS int64
	expected                    *workloads.Value
	stopCheck                   context.CancelFunc
	Report
	ID                string
	N                 uint64
	State             State
	Demonstration     bool
	Created, Deadline time.Time
	History           []Record
	done              chan struct{}
}
type Server struct {
	paused bool
	Quiet  bool
	pb.UnimplementedCoordinatorServer
	mu                 sync.Mutex
	cfg                Config
	nodes              []*node
	policy             scheduler.Policy
	jobs               []*Job
	sequence, rejected uint64
	failure            chan struct{}
	save               func(*Job) error
	recent             []Event
	version            uint64
	rates              [61]bucket
	started            time.Time
	Token              string
}

func New(ctx context.Context, c Config) *Server {
	s := &Server{failure: make(chan struct{}), cfg: c, started: time.Now()}
	go func() {
		ticker := time.NewTicker(20 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.mu.Lock()
				s.tick(time.Now())
				s.mu.Unlock()
			}
		}
	}()
	return s
}
func (s *Server) Workers() []Worker {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.workers()
}
func (s *Server) workers() []Worker {
	out := make([]Worker, 0, len(s.nodes))
	for _, n := range s.nodes {
		out = append(out, n.Worker)
	}
	return out
}

var ErrBusy = errors.New("insufficient slots or queue full")
var ErrInput = errors.New("require 1 <= parts <= min(n,32), n <= 2000000")

func (s *Server) submit(n, count uint64, immediate bool, demo ...bool) (*Job, error) {
	return s.enqueue(Request{Spec: workloads.Spec{N: n}, Parts: count}, immediate, len(demo) > 0 && demo[0])
}
func (s *Server) enqueue(req Request, immediate, demonstration bool) (*Job, error) {
	n, count := req.Units(), req.Parts
	if !req.Valid() || req.Priority < 0 || req.Priority > 5 || count == 0 || count > 32 || n < count || req.Kind == "mandelbrot" && count != 16 {
		return nil, ErrInput
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Failed() {
		return nil, ErrBusy
	}
	active, idle, free := 0, 0, 0
	for _, j := range s.jobs {
		if !j.State.terminal() {
			active++
		}
	}
	for _, w := range s.nodes {
		free += w.free()
		if w.State == Idle {
			idle++
		}
	}

	if demonstration && (idle < 2 || active != 0) {
		return nil, ErrBusy
	}
	if active >= s.cfg.Limit || immediate && free < int(count) {
		return nil, ErrBusy
	}
	now := time.Now()
	if req.Visual && req.Kind != "mandelbrot" {
		return nil, ErrInput
	}
	j := &Job{Visual: req.Visual, fault: req.Fault, Demonstration: demonstration, ID: rand.Text(), N: req.N, Kind: req.Kind, Priority: req.Priority, Iterations: req.Iterations, Seed: req.Seed, expected: req.Expected, State: Queued, Created: now, Deadline: now.Add(s.cfg.Timeout), done: make(chan struct{})}
	for i := range count {
		s.sequence++
		j.Parts = append(j.Parts, Part{Task: s.sequence, First: i*n/count + 1, Last: (i + 1) * n / count, State: Queued})
	}
	s.jobs = append(s.jobs, j)
	s.record(j, nil, "submitted")
	if !s.paused {
		s.tick(now)
	}
	if s.Failed() {
		return nil, ErrBusy
	}
	return j, nil
}
func (s *Server) Submit(n, count uint64) (string, error) {
	j, e := s.submit(n, count, false)
	if e != nil {
		return "", e
	}
	return j.ID, nil
}
func (s *Server) Run(ctx context.Context, n, count uint64) (Report, error) {
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	j, err := s.submit(n, count, true)
	if err != nil {
		return Report{}, err
	}
	select {
	case <-ctx.Done():
		s.Cancel(j.ID)
		return Report{}, ctx.Err()
	case <-s.failure:
		return Report{}, ErrBusy
	case <-j.done:
		if s.Failed() {
			return Report{}, ErrBusy
		}
		if j.State == TimedOut {
			return Report{}, context.DeadlineExceeded
		}
		if !j.Verified {
			return Report{}, errors.New(string(j.State))
		}
		return j.Report, nil
	}
}
func (s *Server) Cancel(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, j := range s.jobs {
		if j.ID == id && !j.State.terminal() {
			s.finish(j, Canceled)
			return !s.Failed()
		}
	}
	return false
}
func (s *Server) Snapshot() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	jobs := make([]*Job, len(s.jobs))
	for i, src := range s.jobs {
		j := *src
		j.Parts = append([]Part(nil), src.Parts...)
		for k := range j.Parts {
			j.Parts[k].Data = nil
		}
		jobs[i] = &j
	}
	b, _ := json.Marshal(struct {
		Jobs     []*Job
		Rejected uint64
	}{jobs, s.rejected})
	return b
}
func (s *Server) record(j *Job, p *Part, event string) {
	r := Record{Tick: clock.Now(), At: time.Now(), Event: event}
	if p != nil {
		r.Task = p.Task
		r.Worker = p.Worker
		r.Attempt = p.Attempt
	}
	if p != nil && p.decision != nil && event == "assigned_"+p.decision.Strategy {
		r.Decision = p.decision
	}
	j.History = append(j.History, r)
	if event == "accepted" {
		s.count(r.At.Unix())
	}
	s.version++
	s.recent = append(s.recent, Event{s.version, j.ID, r})
	if len(s.recent) > 128 {
		s.recent = s.recent[1:]
	}
	if !s.Quiet {
		slog.Info(event, "job", j.ID, "task", r.Task, "worker", r.Worker, "attempt", r.Attempt)
	}
	if s.save != nil && !s.Failed() {
		if err := s.save(j); err != nil {
			slog.Error("durability failure; stopping coordinator", "error", err)
			close(s.failure)
		}
	}
}
func (s *Server) finish(j *Job, state State) {
	if j.stopCheck != nil {
		j.stopCheck()
	}
	j.State = state
	for i := range j.Parts {
		p := &j.Parts[i]
		if !p.State.terminal() {
			p.State = state
		}
	}
	for _, w := range append([]*node(nil), s.nodes...) {
		for _, a := range w.slots {
			if a.j == j {
				s.withdraw(w, a)
			}
		}
	}
	s.record(j, nil, string(state))
	close(j.done)
}
func (s *Server) drop(w *node) {
	if w.State == Offline {
		return
	}
	s.policy.Forget(w.ID)
	w.State = Offline
	close(w.stop)
	for i, n := range s.nodes {
		if n == w {
			s.nodes = append(s.nodes[:i], s.nodes[i+1:]...)
			break
		}
	}
}
func (s *Server) fail(j *Job, p *Part, why string) {
	if int(p.Attempt) > s.cfg.Retries {
		p.State = Dead
		s.record(j, p, why)
		s.finish(j, Dead)
		return
	}
	p.State = Retry
	p.Started = false
	p.Until = time.Now().Add(s.cfg.Backoff << (p.Attempt - 1))
	s.record(j, p, why)
}
func (s *Server) expire(w *node, reason string) {
	s.drop(w)
	for _, a := range w.slots {
		if !a.j.State.terminal() {
			s.fail(a.j, a.p, reason)
		}
	}
}
func (s *Server) tick(now time.Time) {
	if s.Failed() {
		return
	}
	for _, w := range append([]*node(nil), s.nodes...) {
		if w.State == Offline {
			continue
		}
		if now.Sub(w.LastSeen) >= s.cfg.Expiry {
			s.expire(w, "heartbeat_expired")
		} else {
			for _, a := range w.slots {
				if !now.Before(a.p.Until) {
					s.withdraw(w, a)
					s.fail(a.j, a.p, "lease_expired")
				}
			}
		}
	}
	keep := s.jobs[:0]
	for i, j := range s.jobs {
		if j.State.terminal() && i < len(s.jobs)-64 {
			continue
		}
		keep = append(keep, j)
		if j.State.terminal() {
			continue
		}
		if !now.Before(j.Deadline) {
			s.finish(j, TimedOut)
			continue
		}
	}
	clear(s.jobs[len(keep):])
	s.jobs = keep
	if s.paused {
		return
	}
	order := s.jobs
	if s.policy.Name() == scheduler.Priority {
		order = append([]*Job(nil), s.jobs...)
		sort.SliceStable(order, func(a, b int) bool {
			x, y := order[a], order[b]
			return scheduler.Age(x.Priority, x.Created, now) > scheduler.Age(y.Priority, y.Created, now)
		})
	}
	for _, j := range order {
		if j.State.terminal() {
			continue
		}
		for k := range j.Parts {
			p := &j.Parts[k]
			if p.State != Queued && (p.State != Retry || now.Before(p.Until)) {
				continue
			}
			w, d := s.pick(j, now)
			if w == nil {
				return
			}
			p.decision = &d
			w.slots[p.Task] = assignment{j, p}
			w.refresh()
			j.State = Running
			p.State = Running
			p.Worker = w.ID
			p.PID = w.PID
			p.Attempt++
			p.Until = now.Add(s.cfg.Lease)
			s.record(j, p, "assigned_"+d.Strategy)
			if s.Failed() {
				return
			}
			w.inbox <- &pb.Task{Visual: j.Visual, Kind: j.Kind, Size: j.N, Seed: j.Seed, Iterations: j.Iterations, Demonstration: j.Demonstration || j.fault && p.Attempt == 1, Id: p.Task, First: p.First, Last: p.Last, Attempt: p.Attempt}
		}
	}
}
func (s *Server) accept(w *node, r *pb.Result) bool {
	a := w.slots[r.Id]
	p, j := a.p, a.j
	now := time.Now()
	if w.State != Running || p == nil || p.State != Running || r.Id != p.Task || r.Attempt != p.Attempt || !now.Before(p.Until) || !now.Before(j.Deadline) || now.Sub(w.LastSeen) >= s.cfg.Expiry {
		s.rejected++
		return false
	}
	if len(r.Data) != j.spec().Length(p.Last-p.First+1) || j.Kind == "" && r.Sum != workloads.Reference(p.Last)-workloads.Reference(p.First-1) {
		s.rejected++
		s.expire(w, "invalid_result")
		return false
	}
	w.observe(j, p, r.ComputeNs)
	delete(w.slots, r.Id)
	w.refresh()
	p.State = Completed
	p.Data = r.Data
	p.Sum = r.Sum
	j.Sum += r.Sum
	j.SumDecimal = strconv.FormatUint(j.Sum, 10)
	s.record(j, p, "accepted")
	for _, other := range j.Parts {
		if other.State != Completed {
			return true
		}
	}
	s.verify(j)
	return true
}
func (s *Server) Failure() <-chan struct{} { return s.failure }
func (s *Server) Failed() bool {
	select {
	case <-s.failure:
		return true
	default:
		return false
	}
}
