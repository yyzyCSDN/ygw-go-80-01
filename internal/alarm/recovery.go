package alarm

func (s *Service) Recover() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot := s.bridges.BootstrapSnapshot()
	s.bridges.Recover(snapshot)
	s.recovered++
	return nil
}
