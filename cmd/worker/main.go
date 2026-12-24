package main

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"

	"github.com/TahaKlai/ClusterFlow/internal/cluster"
	pb "github.com/TahaKlai/ClusterFlow/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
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
	if os.Getenv("CF_MANAGED") == "1" || os.Getenv("CF_RESEARCH_CHILD") == "1" {
		go func() { io.Copy(io.Discard, os.Stdin); stop() }()
	}
	token := os.Getenv("CF_WORKER_TOKEN")
	if len(token) < 24 {
		slog.Error("CF_WORKER_TOKEN must contain at least 24 characters")
		os.Exit(1)
	}
	ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
	id := rand.Text()
	port := cluster.Setting("WORKER_PORT", 50551, 1024, 65535)
	var transport credentials.TransportCredentials = insecure.NewCredentials()
	if ca := os.Getenv("CF_TLS_CA"); ca != "" && os.Getenv("CF_RESEARCH_CHILD") != "1" {
		creds, e := credentials.NewClientTLSFromFile(ca, "127.0.0.1")
		if e != nil {
			slog.Error("invalid CF_TLS_CA")
			os.Exit(1)
		}
		transport = creds
	}
	conn, err := grpc.NewClient(fmt.Sprintf("127.0.0.1:%d", port), grpc.WithTransportCredentials(transport))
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
