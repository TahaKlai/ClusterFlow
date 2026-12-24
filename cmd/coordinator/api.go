package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/TahaKlai/ClusterFlow/internal/cluster"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
func equal(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }
func live(mux *http.ServeMux, s *cluster.Server, db *cluster.Store, token string, paired func(*http.Request) bool) {
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, map[string]bool{"alive": true}) })
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		var one int
		available := false
		for _, worker := range s.Workers() {
			if worker.State == cluster.Idle || worker.State == cluster.Running {
				available = true
				break
			}
		}
		if db.QueryRowContext(ctx, "SELECT 1").Scan(&one) != nil || !available {
			w.WriteHeader(503)
			return
		}
		writeJSON(w, map[string]bool{"ready": true})
	})
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, s.Metrics(0)) })
	mux.HandleFunc("GET /history", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		offset, err := strconv.ParseUint(q.Get("offset"), 10, 31)
		if q.Get("offset") != "" && err != nil {
			http.Error(w, "invalid offset", 400)
			return
		}
		rows, err := db.History(r.Context(), q.Get("state"), q.Get("id"), int(offset))
		if err != nil {
			http.Error(w, "storage unavailable", 503)
			return
		}
		writeJSON(w, rows)
	})
	mux.HandleFunc("POST /strategy", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		capacity, _ := strconv.Atoi(q.Get("capacity"))
		weight, _ := strconv.Atoi(q.Get("weight"))
		if !s.Configure(q.Get("mode"), q.Get("worker"), capacity, weight) {
			http.Error(w, "Invalid strategy, capacity or weight", 400)
			return
		}
		w.WriteHeader(204)
	})
	slots := make(chan struct{}, 16)
	mux.HandleFunc("GET /events", func(w http.ResponseWriter, r *http.Request) {
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			http.Error(w, "stream capacity", 429)
			return
		}
		c, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer c.CloseNow()
		c.SetReadLimit(512)
		if !paired(r) {
			auth, cancel := context.WithTimeout(r.Context(), 3*time.Second)
			kind, b, err := c.Read(auth)
			cancel()
			if err != nil || kind != websocket.MessageText || !equal(string(b), token) {
				c.Close(websocket.StatusPolicyViolation, "credentials required")
				return
			}
		}
		ctx := c.CloseRead(r.Context())
		timer := time.NewTicker(250 * time.Millisecond)
		defer timer.Stop()
		var seq uint64
		for {
			m := s.Metrics(seq)
			seq = m.Sequence
			write, stop := context.WithTimeout(ctx, 2*time.Second)
			err = wsjson.Write(write, c, m)
			stop()
			if err != nil {
				return
			}
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
			}
		}
	})
}
