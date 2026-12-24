package main

import (
	"context"
	"crypto/rand"
	"github.com/TahaKlai/ClusterFlow/internal/cluster"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAPI(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	db, err := cluster.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := cluster.New(ctx, cluster.DefaultConfig())
	if err = s.Restore(db); err != nil {
		t.Fatal(err)
	}
	key := rand.Text()
	h := routes(s, db, key)
	check := func(method, path, token string, code int) {
		r := httptest.NewRequest(method, "http://127.0.0.1:50880"+path, nil)
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != code {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
	}
	check("POST", "/strategy?mode=priority", "wrong", 401)
	check("POST", "/strategy?mode=bogus", key, 400)
	check("POST", "/strategy?mode=priority", key, 204)
	if s.Metrics(0).Strategy != "priority" {
		t.Fatal("strategy not applied")
	}
	check("POST", "/studies?workers=0", key, 400)
	check("POST", "/jobs?kind=matrix&n=10000&parts=2", key, 400)
	check("GET", "/health", "", 200)
	check("GET", "/ready", "", 503)
	check("GET", "/jobs", "wrong", 401)
	check("POST", "/jobs?n=0&parts=5", key, 400)
	ts := httptest.NewServer(h)
	defer ts.Close()
	c, _, err := websocket.Dial(ctx, "ws"+ts.URL[4:]+"/events", &websocket.DialOptions{Host: "127.0.0.1:50880"})
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseNow()
	if err = c.Write(ctx, websocket.MessageText, []byte(key)); err != nil {
		t.Fatal(err)
	}
	check("POST", "/jobs?n=12&parts=1", key, 202)
	for {
		var m cluster.Metrics
		if err = wsjson.Read(ctx, c, &m); err != nil {
			t.Fatal(err)
		}
		if len(m.Events) > 0 {
			if m.Tasks[cluster.Queued] != 1 || m.Events[0].Event != "submitted" {
				t.Fatal(m)
			}
			check("DELETE", "/jobs/"+m.Events[0].Job, key, 204)
			break
		}
	}
	check("GET", "/history?state=canceled", key, 200)
}
