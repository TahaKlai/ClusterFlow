package main

import (
	"context"
	"crypto/rand"

	"github.com/TahaKlai/ClusterFlow/internal/cluster"
	pb "github.com/TahaKlai/ClusterFlow/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"log/slog"
	"os"
	"os/signal"
	"time"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	id := rand.Text()
	conn, err := grpc.NewClient("127.0.0.1:50551", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		slog.Error("connect", "error", err)
		os.Exit(1)
	}
	defer conn.Close()
	for ctx.Err() == nil {
		err = cluster.ServeWorker(ctx, pb.NewCoordinatorClient(conn), id)
		if ctx.Err() != nil {
			return
		}
		slog.Warn("reconnecting", "error", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}
