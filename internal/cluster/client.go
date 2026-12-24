package cluster

import (
	"context"
	"github.com/TahaKlai/ClusterFlow/internal/clock"
	"github.com/TahaKlai/ClusterFlow/internal/workloads"
	pb "github.com/TahaKlai/ClusterFlow/proto"
	"os"
	"time"
)

func ServeWorker(ctx context.Context, c pb.CoordinatorClient, id string) error {
	return Work(ctx, c, id, 300*time.Millisecond, 1, false)
}
func Work(ctx context.Context, c pb.CoordinatorClient, id string, heartbeat time.Duration, passes int, replay bool) error {
	session, cancel := context.WithCancel(context.WithoutCancel(ctx))
	defer cancel()
	stream, err := c.Join(session)
	if err != nil {
		return err
	}
	capacity := Setting("CAPACITY", 1, 1, 8)
	if err = stream.Send(&pb.Event{Body: &pb.Event_Hello{Hello: &pb.Registration{Id: id, Capacity: uint32(capacity), Weight: uint32(Setting("WEIGHT", capacity, 1, 16)), Slots: true, Pid: int64(os.Getpid())}}}); err != nil {
		return err
	}
	tasks := make(chan *pb.Task)
	failure := make(chan error, 1)
	go func() {
		for {
			t, e := stream.Recv()
			if e != nil {
				failure <- e
				return
			}
			select {
			case tasks <- t:
			case <-session.Done():
				return
			}
		}
	}()
	ticker := time.NewTicker(heartbeat)
	defer ticker.Stop()
	replies := make(chan *pb.Event)
	type slot struct {
		attempt uint32
		stop    context.CancelFunc
		done    chan struct{}
	}
	running := map[uint64]slot{}
	for {
		var event *pb.Event
		select {
		case <-ctx.Done():
			stream.Send(&pb.Event{Body: &pb.Event_Leaving{Leaving: true}})
			stream.CloseSend()
			select {
			case <-failure:
			case <-time.After(500 * time.Millisecond):
			}
			return ctx.Err()
		case err := <-failure:
			return err
		case <-ticker.C:
			event = &pb.Event{Body: &pb.Event_Heartbeat{Heartbeat: true}}
		case t := <-tasks:
			if t.Cancel {
				if old, ok := running[t.Id]; ok && old.attempt == t.Attempt {
					old.stop()
					<-old.done
					delete(running, t.Id)
				}
				continue
			}
			if _, exists := running[t.Id]; exists || len(running) >= capacity {
				return ErrBusy
			}
			taskCtx, stop := context.WithCancel(session)
			done := make(chan struct{})
			running[t.Id] = slot{t.Attempt, stop, done}
			go func(session context.Context) {
				defer close(done)
				start := clock.Now()
				var value workloads.Value
				spec := workloads.Spec{N: t.Size, Kind: t.Kind, Iterations: t.Iterations, Seed: t.Seed}
				if spec.N == 0 {
					spec.N = t.Last
				}
				for i := range passes {
					v, e := spec.Compute(session, t.First, t.Last)
					if e != nil {
						if session.Err() != nil {
							return
						}
						select {
						case failure <- e:
						case <-session.Done():
						}
						return
					}
					value = v
					if i == 0 && (passes > 1 || t.Demonstration || t.Visual) {
						select {
						case replies <- &pb.Event{Body: &pb.Event_Started{Started: t.Id}}:
							if t.Demonstration || t.Visual {
								hold := time.Second
								if t.Attempt == 1 {
									hold = 20 * time.Second
								}
								if t.Visual {
									hold = 650 * time.Millisecond
									if t.First == 1 && t.Attempt == 1 {
										hold = 8 * time.Second
									}
								}
								select {
								case <-session.Done():
									return
								case <-time.After(hold):
								}
							}
						case <-session.Done():
							return
						}
					}
				}
				select {
				case replies <- &pb.Event{Body: &pb.Event_Result{Result: &pb.Result{Id: t.Id, Attempt: t.Attempt, Sum: value.Sum, Data: value.Data, ComputeNs: uint64(clock.Now() - start)}}}:
				case <-session.Done():
				}
			}(taskCtx)
			continue
		case event = <-replies:
			if r := event.GetResult(); r != nil {
				running[r.Id].stop()
				delete(running, r.Id)
			}
		}
		if err := stream.Send(event); err != nil {
			return err
		}
		if replay && event.GetResult() != nil {
			if err := stream.Send(event); err != nil {
				return err
			}
		}
	}
}
