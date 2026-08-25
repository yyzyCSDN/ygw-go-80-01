package panel

import (
	"sort"
	"sync"

	"bridgecontrol/internal/model"
)

type Command struct {
	Bridge model.BridgeID
	Kind   model.CommandKind
	Detail string
	Seq    int
}

type queue struct {
	mu     sync.Mutex
	next   int
	items  map[model.BridgeID][]Command
}

func newQueue() *queue {
	return &queue{items: make(map[model.BridgeID][]Command)}
}

func (q *queue) enqueue(id model.BridgeID, kind model.CommandKind, detail string) int {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.next++
	seq := q.next
	q.items[id] = append(q.items[id], Command{Bridge: id, Kind: kind, Detail: detail, Seq: seq})
	return seq
}

func (q *queue) pending(id model.BridgeID) []Command {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := make([]Command, len(q.items[id]))
	copy(out, q.items[id])
	return out
}

func (q *queue) drain(id model.BridgeID) []Command {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := append([]Command(nil), q.items[id]...)
	q.items[id] = nil
	return out
}

func (q *queue) all() []Command {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := make([]Command, 0)
	for _, items := range q.items {
		out = append(out, items...)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Seq < out[j].Seq })
	return out
}

func (s *Service) Queue(id model.BridgeID, kind model.CommandKind, detail string) int {
	return s.schedule.enqueue(id, kind, detail)
}

func (s *Service) Pending(id model.BridgeID) []Command {
	return s.schedule.pending(id)
}

func (s *Service) Drain(id model.BridgeID) []Command {
	return s.schedule.drain(id)
}

func (s *Service) AllCommands() []Command {
	return s.schedule.all()
}
