package cluster

import (
	"context"
	"github.com/TahaKlai/ClusterFlow/internal/workloads"
	pb "github.com/TahaKlai/ClusterFlow/proto"
	"log/slog"
	"os"
)

func ServeWorker(ctx context.Context, c pb.CoordinatorClient, id string) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stream, err := c.Join(ctx)
	if err != nil {
		return err
	}
	if err = stream.Send(&pb.Event{Body: &pb.Event_Hello{Hello: &pb.Registration{Id: id, Capacity: 1, Pid: int64(os.Getpid())}}}); err != nil {
		return err
	}
	for {
		task, err := stream.Recv()
		if err != nil {
			return err
		}
		sum, err := workloads.Squares(ctx, task.First, task.Last)
		if err != nil {
			return err
		}
		slog.Info("computed", "worker", id, "task", task.Id, "sum", sum)
		if err = stream.Send(&pb.Event{Body: &pb.Event_Result{Result: &pb.Result{Id: task.Id, Sum: sum}}}); err != nil {
			return err
		}
	}
}
