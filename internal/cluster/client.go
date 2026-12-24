package cluster

import (
	"context"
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
	if err = stream.Send(&pb.Event{Body: &pb.Event_Hello{Hello: &pb.Registration{Id: id, Capacity: 1, Pid: int64(os.Getpid())}}}); err != nil {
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
	busy := false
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
			if busy {
				return ErrBusy
			}
			busy = true
			go func() {
				var sum uint64
				for i := range passes {
					v, e := workloads.Squares(session, t.First, t.Last)
					if e != nil {
						select {
						case failure <- e:
						case <-session.Done():
						}
						return
					}
					sum = v
					if i == 0 && (passes > 1 || t.Demonstration) {
						select {
						case replies <- &pb.Event{Body: &pb.Event_Started{Started: t.Id}}:
							if t.Demonstration {
								hold := time.Second
								if t.Attempt == 1 {
									hold = 20 * time.Second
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
				case replies <- &pb.Event{Body: &pb.Event_Result{Result: &pb.Result{Id: t.Id, Attempt: t.Attempt, Sum: sum}}}:
				case <-session.Done():
				}
			}()
			continue
		case event = <-replies:
			if event.GetResult() != nil {
				busy = false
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
