package record

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cespare/xxhash/v2"

	"bridgecontrol/internal/model"
)

func (s *Service) commandID(cmd model.Command) string {
	h := xxhash.New()
	_, _ = h.WriteString(string(cmd.Bridge))
	_, _ = h.WriteString(string(cmd.Kind))
	_, _ = h.WriteString(cmd.CreatedAt.UTC().Format(time.RFC3339Nano))
	return fmt.Sprintf("%016x", h.Sum64())
}

func escapeField(s string) string {
	s = strings.ReplaceAll(s, "%", "%25")
	s = strings.ReplaceAll(s, "|", "%7C")
	return s
}

func encodeCommand(cmd model.Command) string {
	fields := []string{
		cmd.ID,
		string(cmd.Bridge),
		string(cmd.Kind),
		escapeField(cmd.Detail),
		cmd.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
	return strings.Join(fields, "|") + "\n"
}

func (s *Service) Append(cmd model.Command) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return model.ErrRecordClosed
	}
	if cmd.ID == "" {
		cmd.ID = s.commandID(cmd)
	}
	line := encodeCommand(cmd)
	if _, err := s.active.WriteString(line); err != nil {
		return model.ErrRecordWrite
	}
	return nil
}

func (s *Service) Writer() (*os.File, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, model.ErrRecordClosed
	}
	name := filepath.Join(s.dir, fmt.Sprintf("command-%d.log", s.seq))
	f, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}
	s.openHandles++
	return f, nil
}

func (s *Service) Release(f *os.File) error {
	if f == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return model.ErrRecordClosed
	}
	if err := f.Close(); err != nil {
		return err
	}
	if s.openHandles > 0 {
		s.openHandles--
	}
	return nil
}
