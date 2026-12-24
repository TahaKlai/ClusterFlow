package main

import (
	"crypto/rand"
	"github.com/TahaKlai/ClusterFlow/internal/cluster"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

func dashboard(mux *http.ServeMux, s *cluster.Server, key string) func(*http.Request) bool {
	session := rand.Text()
	if len(key) < 16 {
		return func(*http.Request) bool { return false }
	}
	mux.Handle("GET /", http.FileServer(http.Dir("frontend/dist")))
	var mu sync.Mutex
	var next, expires time.Time
	deadline := time.Now().Add(10 * time.Minute)
	mux.HandleFunc("POST /pair", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if time.Now().Before(next) {
			w.WriteHeader(429)
			return
		}
		next = time.Now().Add(time.Second)
		if !expires.IsZero() || time.Now().After(deadline) || !equal(r.Header.Get("X-Pair"), key) {
			w.WriteHeader(401)
			return
		}
		expires = time.Now().Add(8 * time.Hour)
		http.SetCookie(w, &http.Cookie{Name: "cf_session", Value: session, Path: "/", Secure: r.TLS != nil, Expires: expires, HttpOnly: true, SameSite: http.SameSiteStrictMode})
		w.WriteHeader(204)
	})
	mux.HandleFunc("POST /demonstrations", func(w http.ResponseWriter, r *http.Request) {
		id, err := s.Demonstrate()
		if err != nil {
			http.Error(w, "Two idle workers and an empty queue required", 409)
			return
		}
		writeJSON(w, map[string]string{"ID": id})
	})
	mux.HandleFunc("POST /demonstrations/{id}/interrupt", func(w http.ResponseWriter, r *http.Request) {
		if !s.Interrupt(r.PathValue("id")) {
			http.Error(w, "Assignment expired or no spare worker", 409)
			return
		}
		w.WriteHeader(204)
	})
	return func(r *http.Request) bool {
		mu.Lock()
		defer mu.Unlock()
		if !time.Now().Before(expires) {
			return false
		}
		c, e := r.Cookie("cf_session")
		return e == nil && equal(c.Value, session) && (r.Header.Get("X-ClusterFlow") == "dashboard" || r.URL.Path == "/events" && r.Header.Get("Origin") == origin(r))
	}
}
func public(r *http.Request) bool {
	p := r.URL.Path
	return p == "/health" || p == "/ready" || p == "/events" || len(os.Getenv("CF_PAIR")) >= 16 && (p == "/pair" || p == "/" || p == "/logo.svg" || strings.HasPrefix(p, "/assets/"))
}
func origin(r *http.Request) string {
	if r.TLS != nil {
		return "https://127.0.0.1:50880"
	}
	return "http://127.0.0.1:50880"
}
