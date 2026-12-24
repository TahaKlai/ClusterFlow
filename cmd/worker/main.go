package main

import (
	"context"
	"crypto/rand"

	"github.com/TahaKlai/ClusterFlow/internal/cluster"
	pb "github.com/TahaKlai/ClusterFlow/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	token := os.Getenv("CF_WORKER_TOKEN")
	if len(token) < 24 {
		slog.Error("CF_WORKER_TOKEN must contain at least 24 characters")
		os.Exit(1)
	}
	ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
	id := rand.Text()
	conn, err := grpc.NewClient("127.0.0.1:50551", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		slog.Error("connect", "error", err)
		os.Exit(1)
	}
	defer conn.Close()
	for ctx.Err() == nil {
		err = cluster.Work(ctx, pb.NewCoordinatorClient(conn), id, cluster.Millis("HEARTBEAT_MS", 300), cluster.Setting("DEMO_PASSES", 1, 1, 5000), os.Getenv("CF_DEMO_REPLAY") == "1")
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
