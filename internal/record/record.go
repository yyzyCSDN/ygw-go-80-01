package record

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type Service struct {
	mu          sync.Mutex
	dir         string
	active      *os.File
	seq         int
	openHandles int
	closed      bool
}

func NewService(dir string) (*Service, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	s := &Service{dir: dir}
	if err := s.openActive(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Service) openActive() error {
	name := filepath.Join(s.dir, "commands.log")
	f, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	s.active = f
	s.openHandles++
	return nil
}

func (s *Service) Rotate() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return fmt.Errorf("command record closed")
	}
	s.closeActive()
	name := filepath.Join(s.dir, fmt.Sprintf("commands-%d.log", s.seq))
	s.seq++
	f, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	s.active = f
	s.openHandles++
	return nil
}

func (s *Service) closeActive() {
	if s.active != nil {
		_ = s.active.Close()
		s.active = nil
	}
	if s.openHandles > 0 {
		s.openHandles--
	}
}

func (s *Service) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	return s.active.Close()
}

func (s *Service) OpenHandles() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.openHandles
}

func (s *Service) RotationCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.seq
}
