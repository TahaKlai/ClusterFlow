package main

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/TahaKlai/ClusterFlow/internal/cluster"
	pb "github.com/TahaKlai/ClusterFlow/proto"
	"google.golang.org/grpc"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"time"
)

func routes(s *cluster.Server) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /jobs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(s.Snapshot())
	})
	mux.HandleFunc("POST /jobs", func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.ParseUint(r.URL.Query().Get("n"), 10, 64)
		parts, _ := strconv.ParseUint(r.URL.Query().Get("parts"), 10, 64)
		id, err := s.Submit(n, parts)
		if err != nil {
			code := 400
			if errors.Is(err, cluster.ErrBusy) {
				code = 429
			}
			http.Error(w, err.Error(), code)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(202)
		json.NewEncoder(w).Encode(map[string]string{"ID": id})
	})
	mux.HandleFunc("DELETE /jobs/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !s.Cancel(r.PathValue("id")) {
			http.Error(w, "not active", 409)
			return
		}
		w.WriteHeader(204)
	})
	mux.HandleFunc("GET /workers", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s.Workers())
	})
	mux.HandleFunc("POST /squares", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		n, e := strconv.ParseUint(q.Get("n"), 10, 64)
		parts, f := strconv.ParseUint(q.Get("parts"), 10, 64)
		if e != nil || f != nil || r.ContentLength != 0 {
			http.Error(w, "expected n and parts query parameters and empty body", 400)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		report, err := s.Run(ctx, n, parts)
		if err != nil {
			code := 502
			switch {
			case errors.Is(err, cluster.ErrInput):
				code = 400
			case errors.Is(err, cluster.ErrBusy):
				code = 503
			case errors.Is(err, context.DeadlineExceeded):
				code = 504
			}
			http.Error(w, err.Error(), code)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(report)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "127.0.0.1:50880" || r.Header.Get("Origin") != "" {
			http.Error(w, "local CLI only", 403)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	if err := run(); err != nil {
		slog.Error("coordinator", "error", err)
		os.Exit(1)
	}
}
func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	l, err := net.Listen("tcp", "127.0.0.1:50551")
	if err != nil {
		return err
	}
	s := cluster.New(ctx, cluster.Environment())
	g := grpc.NewServer(grpc.MaxRecvMsgSize(1024))
	pb.RegisterCoordinatorServer(g, s)
	defer g.Stop()
	api := &http.Server{Addr: "127.0.0.1:50880", Handler: routes(s), ReadTimeout: 3 * time.Second, WriteTimeout: 7 * time.Second, IdleTimeout: 15 * time.Second, MaxHeaderBytes: 4096}
	errs := make(chan error, 2)
	go func() { errs <- g.Serve(l) }()
	go func() { errs <- api.ListenAndServe() }()
	select {
	case err := <-errs:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		return api.Shutdown(shutdown)
	}
}
