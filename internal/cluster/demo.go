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
