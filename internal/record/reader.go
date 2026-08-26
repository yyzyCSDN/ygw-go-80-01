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
		cmd, ok := decodeCommand(line)
		if !ok {
			continue
		}
		out = append(out, cmd)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func unescapeField(s string) string {
	s = strings.ReplaceAll(s, "%7C", "|")
	s = strings.ReplaceAll(s, "%25", "%")
	return s
}

func decodeCommand(line string) (model.Command, bool) {
	parts := strings.SplitN(line, "|", 5)
	if len(parts) < 5 {
		return model.Command{}, false
	}
	at, err := time.Parse(time.RFC3339Nano, parts[4])
	if err != nil {
		return model.Command{}, false
	}
	return model.Command{
		ID:        parts[0],
		Bridge:    model.BridgeID(parts[1]),
		Kind:      model.CommandKind(parts[2]),
		Detail:    unescapeField(parts[3]),
		CreatedAt: at,
	}, true
}
