package main

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/TahaKlai/ClusterFlow/internal/cluster"
	"github.com/TahaKlai/ClusterFlow/internal/workloads"
	pb "github.com/TahaKlai/ClusterFlow/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

func routes(s *cluster.Server, db *cluster.Store, token string) http.Handler {
	mux := http.NewServeMux()
	studies(mux, db)
	paired := dashboard(mux, s, os.Getenv("CF_PAIR"))
	live(mux, s, db, token, paired)
	mux.HandleFunc("GET /jobs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(s.Snapshot())
	})
	mux.HandleFunc("POST /jobs", func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.ParseUint(r.URL.Query().Get("n"), 10, 64)
		parts, _ := strconv.ParseUint(r.URL.Query().Get("parts"), 10, 64)
		q := r.URL.Query()
		parse := func(key string, def int) int {
			if !q.Has(key) {
				return def
			}
			v, e := strconv.ParseUint(q.Get(key), 10, 32)
			if e != nil {
				return -1
			}
			return int(v)
		}
		priority, it, seed := parse("priority", 0), parse("iterations", 128), parse("seed", 42)
		if seed < 0 || it < 0 {
			http.Error(w, "invalid parameters", 400)
			return
		}
		j, err := s.Launch(cluster.Request{Spec: workloads.Spec{Kind: q.Get("kind"), N: n, Iterations: uint32(it), Seed: uint32(seed)}, Visual: q.Get("visual") == "1", Priority: priority, Parts: parts})
		if err != nil {
			code := 400
			if s.Failed() {
				http.Error(w, "storage unavailable", 503)
				return
			}
			if errors.Is(err, cluster.ErrBusy) {
				code = 429
			}
			http.Error(w, err.Error(), code)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(202)
		json.NewEncoder(w).Encode(map[string]string{"ID": j.ID})
	})
	mux.HandleFunc("DELETE /jobs/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !s.Cancel(r.PathValue("id")) {
			if s.Failed() {
				http.Error(w, "storage unavailable", 503)
				return
			}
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
		if s.Failed() {
			w.WriteHeader(503)
			return
		}
		if r.Host != "127.0.0.1:50880" || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != origin(r)) {
			http.Error(w, "local CLI only", 403)
			return
		}
		if r.ContentLength != 0 || len(r.RequestURI) > 1024 {
			http.Error(w, "request too large", 413)
			return
		}
		if !public(r) && !paired(r) && !equal(r.Header.Get("Authorization"), "Bearer "+token) {
			http.Error(w, "unauthorized", 401)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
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
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if os.Getenv("CF_MANAGED") == "1" {
		go func() { io.Copy(io.Discard, os.Stdin); stop() }()
	}
	l, err := net.Listen("tcp", "127.0.0.1:50551")
	if err != nil {
		return err
	}
	defer l.Close()
	token, key := os.Getenv("CF_API_TOKEN"), os.Getenv("CF_WORKER_TOKEN")
	if len(token) < 24 || len(key) < 24 || token == key {
		return errors.New("set distinct CF_WORKER_TOKEN and CF_API_TOKEN of at least 24 characters")
	}
	db, err := cluster.Open(os.Getenv("CF_DB"))
	if err != nil {
		return err
	}
	defer db.Close()
	s := cluster.New(ctx, cluster.Environment())
	s.Token = key
	if err := s.Restore(db); err != nil {
		return err
	}
	var retention <-chan time.Time
	keep := 0
	if raw := os.Getenv("CF_HISTORY_KEEP"); raw != "" {
		n, e := strconv.ParseUint(raw, 10, 31)
		if e != nil {
			return errors.New("invalid CF_HISTORY_KEEP")
		}
		keep = int(n)
		timer := time.NewTicker(time.Minute)
		defer timer.Stop()
		retention = timer.C
	}
	cert, priv := os.Getenv("CF_TLS_CERT"), os.Getenv("CF_TLS_KEY")
	opts := []grpc.ServerOption{grpc.MaxRecvMsgSize(256 << 10), grpc.MaxConcurrentStreams(32)}
	if cert != "" || priv != "" {
		creds, e := credentials.NewServerTLSFromFile(cert, priv)
		if e != nil {
			return e
		}
		opts = append(opts, grpc.Creds(creds))
	}
	g := grpc.NewServer(opts...)
	pb.RegisterCoordinatorServer(g, s)
	defer g.Stop()
	api := &http.Server{Addr: "127.0.0.1:50880", Handler: routes(s, db, token), ReadTimeout: 3 * time.Second, WriteTimeout: 7 * time.Second, IdleTimeout: 15 * time.Second, MaxHeaderBytes: 4096}
	errs := make(chan error, 2)
	go func() { errs <- g.Serve(l) }()
	go func() {
		if cert != "" {
			errs <- api.ListenAndServeTLS(cert, priv)
			return
		}
		errs <- api.ListenAndServe()
	}()
	for {
		select {
		case <-retention:
			if _, e := s.Prune(db, keep); e != nil {
				slog.Error("history cleanup failed")
			}
		case <-s.Failure():
			stop()
			api.Close()
			return errors.New("history write failed, check disk and restart")
		case err := <-errs:
			return err
		case <-ctx.Done():
			shutdown, cancel := context.WithTimeout(context.Background(), 6*time.Second)
			defer cancel()
			return api.Shutdown(shutdown)
		}
	}
}
