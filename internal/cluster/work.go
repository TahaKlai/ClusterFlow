package cluster

import (
	"context"
	"github.com/TahaKlai/ClusterFlow/internal/clock"
	"github.com/TahaKlai/ClusterFlow/internal/workloads"
	"time"
)

type Request struct {
	Visual bool
	Fault  bool
	workloads.Spec
	Parts    uint64
	Priority int
	Expected *workloads.Value
}

func (j *Job) spec() workloads.Spec {
	return workloads.Spec{N: j.N, Kind: j.Kind, Seed: j.Seed, Iterations: j.Iterations}
}

// Batch is used by the isolated experiment coordinator. All jobs become
// eligible at a common barrier, including the lowest priority ones.
func (s *Server) Batch(ctx context.Context, in []Request) ([]*Job, error) {
	s.mu.Lock()
	s.paused = true
	s.mu.Unlock()
	jobs := make([]*Job, 0, len(in))
	for _, r := range in {
		j, err := s.Launch(r)
		if err != nil {
			s.mu.Lock()
			s.paused = false
			s.mu.Unlock()
			return nil, err
		}
		jobs = append(jobs, j)
	}
	s.mu.Lock()
	s.paused = false
	s.tick(time.Now())
	s.mu.Unlock()
	for _, j := range jobs {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-j.done:
			if !j.Verified {
				return nil, ErrInput
			}
		}
	}
	return jobs, nil
}
func (s *Server) Launch(req Request) (*Job, error) { return s.enqueue(req, false, false) }
func (j *Job) Done() <-chan struct{}               { return j.done }

var checks = make(chan struct{}, 2)

func (s *Server) verify(j *Job) {
	spec := j.spec()
	v := make([]workloads.Value, len(j.Parts))
	for i, p := range j.Parts {
		v[i] = workloads.Value{Sum: p.Sum, Data: p.Data}
	}
	actual := spec.Combine(v)
	j.DistributedNS = time.Since(j.Created).Nanoseconds()
	finalize := func(ref workloads.Value) {
		j.Verified = actual.Equal(ref)
		if !j.Verified {
			s.record(j, nil, "reference_mismatch")
			s.finish(j, Dead)
			return
		}
		j.Result = spec.Describe(actual)
		s.finish(j, Completed)
	}
	if j.expected != nil {
		finalize(*j.expected)
		return
	}
	if j.Kind == "" {
		finalize(workloads.Value{Sum: workloads.Reference(j.N)})
		return
	}
	ctx, cancel := context.WithDeadline(context.Background(), j.Deadline)
	j.stopCheck = cancel
	go func() {
		select {
		case checks <- struct{}{}:
		case <-ctx.Done():
			return
		}
		start := clock.Now()
		ref, err := spec.Sequential(ctx)
		elapsed := clock.Now() - start
		<-checks
		s.mu.Lock()
		defer s.mu.Unlock()
		if j.State.terminal() {
			return
		}
		if err != nil || ctx.Err() != nil {
			s.finish(j, TimedOut)
			return
		}
		j.SequentialNS = elapsed
		finalize(ref)
	}()
}
