package record

import (
	"os"
	"path/filepath"
)

type Stats struct {
	Rotations int
	OpenFiles int
	Dir       string
	Active    string
}

func (s *Service) Stats() Stats {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Stats{
		Rotations: s.seq,
		OpenFiles: s.openHandles,
		Dir:       s.dir,
		Active:    s.active.Name(),
	}
}

func (s *Service) DiskUsage() (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var total int64
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return 0, err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		total += info.Size()
	}
	return total, nil
}

func (s *Service) ActivePath() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return filepath.Join(s.dir, "commands.log")
}
