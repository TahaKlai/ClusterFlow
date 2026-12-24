package cluster

func (s *Server) Demonstrate() (string, error) {
	j, err := s.submit(2000000, 1, true, true)
	if err != nil {
		return "", err
	}
	return j.ID, nil
}

// Interrupt only the first assignment of a demonstration. Keep the slot
// suspect until normal heartbeat expiry fences the old attempt.
func (s *Server) Interrupt(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	idle := 0
	for _, w := range s.nodes {
		if w.State == Idle {
			idle++
		}
	}
	for _, w := range s.nodes {
		if w.State != Running {
			continue
		}
		for _, a := range w.slots {
			if !a.j.Visual || a.j.ID != id || a.p.First != 1 || a.p.Attempt != 1 || !a.p.Started {
				continue
			}
			spare := false
			for _, other := range s.nodes {
				if other != w && (other.State == Idle || other.State == Running) {
					spare = true
				}
			}
			if !spare {
				return false
			}
			for _, other := range w.slots {
				if other.j != a.j {
					return false
				}
			}
			s.record(a.j, a.p, "injected_disconnect")
			w.State = Suspect
			close(w.interrupt)
			return true
		}
	}
	if idle == 0 {
		return false
	}
	for _, w := range s.nodes {
		if w.State == Running && w.job.ID == id && w.job.Demonstration && w.part.Started && w.part.Attempt == 1 {
			s.record(w.job, w.part, "injected_disconnect")
			w.State = Suspect
			close(w.interrupt)
			return true
		}
	}
	return false
}
