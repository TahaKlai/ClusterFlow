package main

import (
	"crypto/rand"
	"github.com/TahaKlai/ClusterFlow/internal/cluster"
	"net/http/httptest"
	"testing"
)

func TestDashboardPair(t *testing.T) {
	key := rand.Text()
	t.Setenv("CF_PAIR", key)
	h := routes(cluster.New(t.Context(), cluster.DefaultConfig()), nil, rand.Text())
	req := httptest.NewRequest("POST", "http://127.0.0.1:50880/pair", nil)
	req.Header.Set("X-Pair", key)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 204 || !w.Result().Cookies()[0].HttpOnly {
		t.Fatal(w.Code)
	}
	cookie := w.Result().Cookies()[0]
	for _, tc := range []struct {
		origin string
		header bool
		code   int
	}{{"", false, 401}, {"https://example.org", true, 403}, {"", true, 409}} {
		r := httptest.NewRequest("POST", "http://127.0.0.1:50880/demonstrations", nil)
		r.AddCookie(cookie)
		r.Header.Set("Origin", tc.origin)
		if tc.header {
			r.Header.Set("X-ClusterFlow", "dashboard")
		}
		w = httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.code {
			t.Fatal(w.Code)
		}
	}
}
