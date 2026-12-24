// Package research runs isolated, authenticated gRPC experiments on loopback.
package research

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"github.com/TahaKlai/ClusterFlow/internal/clock"
	"github.com/TahaKlai/ClusterFlow/internal/cluster"
	"github.com/TahaKlai/ClusterFlow/internal/scheduler"
	"github.com/TahaKlai/ClusterFlow/internal/workloads"
	pb "github.com/TahaKlai/ClusterFlow/proto"
	"google.golang.org/grpc"
	"math"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"time"
)

type Config struct {
	Workers, Reps           int
	Profile, Scenario, Mode string
}
type Row struct {
	Config
	Run, Slots                                                                                                                       int
	TotalMS, JobsSec, MeanMS, P50, P95, QueueMS, PickUS, Utilization, Fairness, Speedup, Efficiency, DetectionMS, RecoveryMS, HighMS float64
	Counts                                                                                                                           []int
	Busy                                                                                                                             []float64
	Latencies                                                                                                                        []float64
}

var modes = []string{scheduler.Round, scheduler.Weighted, scheduler.Least, scheduler.Resource}
var scenarios = []string{"small", "large", "mixed", "uneven", "failure", "priority", "pi", "matrix", "sort", "integrate", "mandelbrot", "squares"}

func (c Config) Valid() bool {
	return c.Workers >= 1 && c.Workers <= 8 && c.Reps >= 2 && c.Reps <= 8 && (c.Profile == "equal" || c.Profile == "varied") && (c.Mode == "all" || scheduler.Valid(c.Mode)) && slices.Contains(scenarios, c.Scenario) && (c.Scenario != "failure" || c.Workers > 1)
}
func (c Config) algorithms() []string {
	if c.Mode != "all" {
		return []string{c.Mode}
	}
	if c.Scenario == "priority" {
		return []string{scheduler.Least, scheduler.Priority}
	}
	return modes
}
func (c Config) Total() int { return (1 + len(c.algorithms())) * c.Reps }
func capacity(profile string, i int) int {
	if profile == "varied" && i%4 == 1 {
		return 2
	}
	return 1
}
func pool(ctx context.Context, c Config) (*cluster.Server, func(), error) {
	root, stop := context.WithCancel(ctx)
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		stop()
		return nil, nil, e
	}
	cfg := cluster.DefaultConfig()
	cfg.Expiry = 450 * time.Millisecond
	cfg.Backoff = 50 * time.Millisecond
	s := cluster.New(root, cfg)
	s.Quiet = true
	s.Token = rand.Text()
	g := grpc.NewServer(grpc.MaxRecvMsgSize(256 << 10))
	pb.RegisterCoordinatorServer(g, s)
	go g.Serve(l)
	var procs []*exec.Cmd
	closeAll := func() {
		stop()
		g.Stop()
		for _, p := range procs {
			p.Wait()
		}
	}
	binary, e := os.Executable()
	if e != nil {
		closeAll()
		return nil, nil, e
	}
	file := "worker"
	if runtime.GOOS == "windows" {
		file += ".exe"
	}
	for i := range c.Workers {
		cap := capacity(c.Profile, i)
		p := exec.CommandContext(root, filepath.Join(filepath.Dir(binary), file))
		p.Env = append(os.Environ(), "CF_RESEARCH_CHILD=1", "CF_WORKER_TOKEN="+s.Token, "CF_API_TOKEN=", "CF_PAIR=", "CF_DEMO_REPLAY=0", "CF_DEMO_PASSES=1", "CF_HEARTBEAT_MS=75", fmt.Sprintf("CF_WORKER_PORT=%d", l.Addr().(*net.TCPAddr).Port), fmt.Sprintf("CF_CAPACITY=%d", cap), fmt.Sprintf("CF_WEIGHT=%d", cap), fmt.Sprintf("GOMAXPROCS=%d", cap))
		if _, e := p.StdinPipe(); e != nil {
			closeAll()
			return nil, nil, e
		}
		if e := p.Start(); e != nil {
			closeAll()
			return nil, nil, e
		}
		procs = append(procs, p)
		deadline := time.Now().Add(5 * time.Second)
		for len(s.Workers()) < i+1 {
			if time.Now().After(deadline) || ctx.Err() != nil {
				closeAll()
				return nil, nil, errors.New("worker registration interrupted")
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	return s, closeAll, nil
}

const batch = 24

func inputs(scenario string) []cluster.Request {
	out := make([]cluster.Request, batch)
	for i := range out {
		k := scenario
		if k == "mixed" || k == "priority" || k == "failure" {
			k = []string{"large", "small", "sort", "integrate"}[i%4]
		}
		n := uint64(2000000)
		switch k {
		case "squares":
			k = ""
		case "small":
			k = "pi"
			n = 20000
		case "matrix", "large":
			k = "matrix"
			n = 128
		case "uneven":
			k = "matrix"
			n = []uint64{40, 56, 152, 80, 96, 48}[i%6]
		case "sort":
			n = 16384
		case "mandelbrot":
			n = 128
		case "integrate":
			n = 500000
		}
		req := cluster.Request{Spec: workloads.Spec{N: n, Kind: k, Seed: uint32(42 + i), Iterations: 96}, Parts: 1}
		if k == "mandelbrot" {
			req.Parts = 16
		}
		if scenario == "priority" && i%4 == 3 {
			req.Priority = 5
		}
		if scenario == "failure" && i == 0 {
			req.Fault = true
		}
		out[i] = req
	}
	return out
}
func percentile(xs []float64, p float64) float64 {
	sorted := slices.Clone(xs)
	slices.Sort(sorted)
	return sorted[int(math.Ceil(p*float64(len(xs))))-1]
}
func jain(x []float64) float64 {
	var sum, sq float64
	for _, v := range x {
		sum += v
		sq += v * v
	}
	if sq == 0 {
		return 0
	}
	return sum * sum / (float64(len(x)) * sq)
}
func ms(ns int64) float64 { return float64(ns) / 1e6 }
func (r *Row) summary(base float64) {
	for _, v := range r.Latencies {
		r.MeanMS += v / float64(len(r.Latencies))
	}
	r.P50 = percentile(r.Latencies, .5)
	r.P95 = percentile(r.Latencies, .95)
	r.JobsSec = 1000 * float64(len(r.Latencies)) / r.TotalMS
	r.Speedup = base / r.TotalMS
	r.Efficiency = r.Speedup / float64(r.Slots)
}
func baseline(ctx context.Context, c Config, in []cluster.Request) (Row, error) {
	r := Row{Config: c, Slots: 1}
	r.Mode = "sequential"
	t := clock.Now()
	for i, req := range in {
		ref, e := req.Sequential(ctx)
		if e != nil {
			return r, e
		}
		in[i].Expected = &ref
		r.Latencies = append(r.Latencies, ms(clock.Now()-t))
		if req.Priority > 0 {
			r.HighMS += r.Latencies[i] / 6
		}
	}
	r.TotalMS = ms(clock.Now() - t)
	r.summary(r.TotalMS)
	return r, nil
}
func sample(ctx context.Context, s *cluster.Server, c Config, in []cluster.Request, base float64) (Row, error) {
	r := Row{Config: c}
	workers := s.Workers()
	index := map[string]int{}
	for i, w := range workers {
		index[w.ID] = i
		r.Slots += int(w.Capacity)
	}
	r.Busy = make([]float64, len(workers))
	r.Counts = make([]int, len(workers))
	t := clock.Now()
	jobs, e := s.Batch(ctx, in)
	if e != nil {
		return r, e
	}
	r.TotalMS = ms(clock.Now() - t)
	var decisions int
	for _, j := range jobs {
		end := j.History[len(j.History)-1].Tick
		r.Latencies = append(r.Latencies, ms(end-t))
		if j.Priority > 0 {
			r.HighMS += ms(end-t) / 6
		}
		assigned := map[uint64]int64{}
		var fault int64
		for _, event := range j.History {
			if event.Decision != nil {
				decisions++
				if event.Attempt == 1 {
					r.QueueMS += ms(event.Tick - t)
				}
				r.PickUS += float64(event.Decision.OverheadNS) / 1e3
				assigned[event.Task] = event.Tick
			}
			if event.Event == "injected_disconnect" {
				fault = event.Tick
				r.RecoveryMS = ms(end - fault)
			}
			if event.Event == "heartbeat_expired" && fault != 0 {
				r.DetectionMS = ms(event.Tick - fault)
			}
			if event.Event == "accepted" || event.Event == "heartbeat_expired" {
				i, ok := index[event.Worker]
				if !ok {
					return r, errors.New("worker membership changed")
				}
				r.Busy[i] += ms(event.Tick - assigned[event.Task])
				if event.Event == "accepted" {
					r.Counts[i]++
				}
			}
		}
	}
	if c.Scenario == "failure" && r.DetectionMS == 0 {
		return r, errors.New("missing failure event")
	}
	r.PickUS /= float64(decisions)
	shares := make([]float64, len(workers))
	total := 0
	for i, w := range workers {
		cap := float64(w.Capacity)
		shares[i] = float64(r.Counts[i]) / cap
		total += r.Counts[i]
		r.Utilization += r.Busy[i] / (float64(r.Slots) * r.TotalMS)
		r.Busy[i] /= cap * r.TotalMS
	}
	r.QueueMS /= float64(total)
	r.Fairness = jain(shares)
	r.summary(base)
	return r, nil
}
func Run(ctx context.Context, c Config, emit func(Row)) error {
	if !c.Valid() {
		return errors.New("invalid experiment")
	}
	in := inputs(c.Scenario)
	var rows []Row
	for i := 0; i <= c.Reps; i++ {
		r, e := baseline(ctx, c, in)
		if e != nil {
			return e
		}
		if i > 0 {
			r.Run = i
			rows = append(rows, r)
			emit(r)
		}
	}
	algs := c.algorithms()
	if c.Scenario != "failure" {
		s, closeAll, e := pool(ctx, c)
		if e != nil {
			return e
		}
		defer closeAll()
		for _, mode := range algs {
			c.Mode = mode
			s.Configure(mode, "", 0, 0)
			if _, e = sample(ctx, s, c, in, rows[0].TotalMS); e != nil {
				return e
			}
		}
		for i, base := range rows {
			for k := range algs {
				mode := algs[(k+i)%len(algs)]
				c.Mode = mode
				s.Configure(mode, "", 0, 0)
				r, e := sample(ctx, s, c, in, base.TotalMS)
				if e != nil {
					return e
				}
				r.Run = i + 1
				emit(r)
			}
		}
		return nil
	}
	// Restart the isolated pool outside every timed failure trial.
	for i := 0; i <= c.Reps; i++ {
		for k := range algs {
			c.Mode = algs[(i+k)%len(algs)]
			s, closeAll, e := pool(ctx, c)
			if e != nil {
				return e
			}
			s.Configure(c.Mode, "", 0, 0)
			r, e := sample(ctx, s, c, in, rows[max(i-1, 0)].TotalMS)
			closeAll()
			if e != nil {
				return e
			}
			if i > 0 {
				r.Run = i
				emit(r)
			}
		}
	}
	return nil
}
