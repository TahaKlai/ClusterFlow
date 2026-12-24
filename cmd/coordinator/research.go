package main

import (
	"context"
	"encoding/json"
	"github.com/TahaKlai/ClusterFlow/internal/cluster"
	"github.com/TahaKlai/ClusterFlow/internal/research"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"
)

type experiment struct {
	Started time.Time
	State   string
	Config  research.Config
	Total   int
	Rows    []research.Row
}

func studies(mux *http.ServeMux, db *cluster.Store) {
	if db == nil {
		return
	}
	var mu sync.Mutex
	var current *experiment
	var cancel context.CancelFunc
	if _, err := db.Exec("CREATE TABLE IF NOT EXISTS studies (data BLOB NOT NULL)"); err != nil {
		panic(err)
	}
	mux.HandleFunc("GET /studies", func(w http.ResponseWriter, r *http.Request) {
		rows, e := db.QueryContext(r.Context(), "SELECT data FROM studies ORDER BY rowid DESC LIMIT 12")
		if e != nil {
			http.Error(w, "history unavailable", 503)
			return
		}
		defer rows.Close()
		history := []json.RawMessage{}
		for rows.Next() {
			var b []byte
			if e := rows.Scan(&b); e != nil {
				http.Error(w, "history unavailable", 503)
				return
			}
			history = append(history, b)
		}
		rows.Close()
		mu.Lock()
		defer mu.Unlock()
		writeJSON(w, map[string]any{"Current": current, "History": history})
	})
	mux.HandleFunc("GET /study-data", func(w http.ResponseWriter, r *http.Request) {
		b, e := os.ReadFile("benchmarks/runs.json")
		if e != nil || !json.Valid(b) {
			writeJSON(w, []int{})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(b)
	})
	mux.HandleFunc("DELETE /studies", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if cancel == nil {
			w.WriteHeader(409)
			return
		}
		cancel()
		w.WriteHeader(204)
	})
	mux.HandleFunc("POST /studies", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		n, _ := strconv.Atoi(q.Get("workers"))
		reps, _ := strconv.Atoi(q.Get("reps"))
		c := research.Config{Workers: n, Reps: reps, Profile: q.Get("profile"), Scenario: q.Get("scenario"), Mode: q.Get("mode")}
		if !c.Valid() {
			http.Error(w, "Invalid experiment. Failure needs at least two workers.", 400)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if cancel != nil {
			http.Error(w, "Experiment already running", 409)
			return
		}
		ctx, stop := context.WithTimeout(context.Background(), 4*time.Minute)
		cancel = stop
		x := &experiment{Started: time.Now(), Config: c, Total: c.Total(), State: "running", Rows: []research.Row{}}
		current = x
		go func() {
			defer stop()
			err := research.Run(ctx, c, func(row research.Row) { mu.Lock(); x.Rows = append(x.Rows, row); mu.Unlock() })
			mu.Lock()
			defer mu.Unlock()
			cancel = nil
			x.State = "completed"
			if ctx.Err() != nil {
				x.State = "canceled"
			} else if err != nil {
				x.State = "failed"
			}
			b, e := json.Marshal(x)
			if e == nil {
				_, e = db.Exec("INSERT INTO studies(data) VALUES(?)", b)
			}
			if e != nil {
				x.State = "storage error"
			}
		}()
		w.WriteHeader(202)
		writeJSON(w, c)
	})
}
