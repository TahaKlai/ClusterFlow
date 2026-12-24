package cluster

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/TahaKlai/ClusterFlow/internal/workloads"
	_ "github.com/ncruces/go-sqlite3/driver"
	"time"
)

type Store struct{ *sql.DB }

func Open(path string) (*Store, error) {
	if path == "" {
		path = "clusterflow.db"
	}
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec("CREATE TABLE IF NOT EXISTS jobs (id TEXT PRIMARY KEY, state TEXT NOT NULL, data BLOB NOT NULL)")
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db}, nil
}
func (db *Store) put(j *Job) error {
	b, err := json.Marshal(j)
	if err != nil {
		return err
	}
	_, err = db.Exec("INSERT INTO jobs VALUES(?,?,?) ON CONFLICT(id) DO UPDATE SET state=excluded.state,data=excluded.data", j.ID, j.State, b)
	return err
}
func (db *Store) History(ctx context.Context, state, id string, offset int) ([]json.RawMessage, error) {
	rows, err := db.QueryContext(ctx, "SELECT data FROM jobs WHERE (?='' OR state=?) AND (?='' OR id=?) ORDER BY rowid DESC LIMIT 25 OFFSET ?", state, state, id, id, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []json.RawMessage{}
	for rows.Next() {
		var b []byte
		if err := rows.Scan(&b); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// Restore before serving either listener. The persisted assignment consumes
// a retry even when the coordinator died before dispatch reached the worker.
func (s *Server) Restore(db *Store) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, err := db.Query("SELECT data FROM jobs WHERE state IN ('queued','running','backoff') OR rowid IN (SELECT rowid FROM jobs ORDER BY rowid DESC LIMIT 64) ORDER BY rowid")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var b []byte
		if err := rows.Scan(&b); err != nil {
			return err
		}
		j := new(Job)
		if err := json.Unmarshal(b, j); err != nil {
			return err
		}
		j.done = make(chan struct{})
		for _, p := range j.Parts {
			if p.Task > s.sequence {
				s.sequence = p.Task
			}
		}
		s.jobs = append(s.jobs, j)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	s.save = db.put
	for _, j := range s.jobs {
		if j.State.terminal() {
			close(j.done)
			continue
		}
		complete := true
		for i := range j.Parts {
			p := &j.Parts[i]
			if p.State == Dead {
				s.finish(j, Dead)
				break
			}
			if p.State != Completed {
				complete = false
			}
			if p.State == Running {
				s.fail(j, p, "coordinator_restart")
				if j.State.terminal() {
					break
				}
			}
		}
		if !j.State.terminal() && complete {
			j.Verified = j.Sum == workloads.Reference(j.N)
			s.finish(j, Completed)
		}
	}
	s.tick(time.Now())
	return nil
}

type Event struct {
	Sequence uint64
	Job      string
	Record
}
type bucket struct {
	second int64
	count  int
}

func (s *Server) count(second int64) {
	b := &s.rates[second%61]
	if b.second != second {
		*b = bucket{second: second}
	}
	b.count++
}

// Only complete wall-clock seconds from this process are observable.
func (s *Server) throughput(now time.Time) []int {
	out := make([]int, 0, 60)
	for second := max(now.Unix()-60, s.started.Unix()+1); second < now.Unix(); second++ {
		b := s.rates[second%61]
		if b.second != second {
			b.count = 0
		}
		out = append(out, b.count)
	}
	return out
}

type Metrics struct {
	Strategy           string
	Throughput         []int
	Started            time.Time
	Workers            []Worker
	Jobs, Tasks        map[State]int
	Rejected, Sequence uint64
	Events             []Event
	At                 time.Time
}

func (s *Server) Metrics(after uint64) Metrics {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := Metrics{Strategy: s.policy.Name(), Started: s.started, Workers: s.workers(), Jobs: map[State]int{}, Tasks: map[State]int{}, Rejected: s.rejected, Sequence: s.version, At: time.Now()}
	m.Throughput = s.throughput(m.At)
	for _, j := range s.jobs {
		m.Jobs[j.State]++
		for _, p := range j.Parts {
			m.Tasks[p.State]++
		}
	}
	for _, e := range s.recent {
		if e.Sequence > after {
			m.Events = append(m.Events, e)
		}
	}
	return m
}
