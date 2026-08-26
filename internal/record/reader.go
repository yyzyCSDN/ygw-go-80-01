package record

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"time"

	"bridgecontrol/internal/model"
)

func (s *Service) ReadAll() ([]model.Command, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, model.ErrRecordClosed
	}
	name := filepath.Join(s.dir, "commands.log")
	file, err := os.Open(name)
	if err != nil {
		if os.IsNotExist(err) {
			return []model.Command{}, nil
		}
		return nil, err
	}
	defer file.Close()
	var out []model.Command
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 5)
		if len(parts) < 5 {
			continue
		}
		at, _ := time.Parse(time.RFC3339Nano, parts[4])
		out = append(out, model.Command{
			ID:        parts[0],
			Bridge:    model.BridgeID(parts[1]),
			Kind:      model.CommandKind(parts[2]),
			Detail:    parts[3],
			CreatedAt: at,
		})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}




