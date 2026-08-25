package interlock

import (
	"sort"
	"sync"

	"bridgecontrol/internal/model"
)

type ConflictRule struct {
	BridgeA model.BridgeID
	BridgeB model.BridgeID
}

type ConflictTable struct {
	mu    sync.RWMutex
	rules map[string]ConflictRule
}

func NewConflictTable() *ConflictTable {
	return &ConflictTable{rules: make(map[string]ConflictRule)}
}

func pairKey(a, b model.BridgeID) string {
	if a <= b {
		return string(a) + "|" + string(b)
	}
	return string(b) + "|" + string(a)
}

func (t *ConflictTable) Add(a, b model.BridgeID) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.rules[pairKey(a, b)] = ConflictRule{BridgeA: a, BridgeB: b}
}

func (t *ConflictTable) ConflictsWith(a, b model.BridgeID) bool {
	t.mu.RLock()
	defer t.mu.RUnlock()
	_, ok := t.rules[pairKey(a, b)]
	return ok
}

func (t *ConflictTable) Snapshot() []ConflictRule {
	t.mu.RLock()
	defer t.mu.RUnlock()
	out := make([]ConflictRule, 0, len(t.rules))
	for _, rule := range t.rules {
		out = append(out, rule)
	}
	sort.Slice(out, func(i, j int) bool {
		return pairKey(out[i].BridgeA, out[i].BridgeB) < pairKey(out[j].BridgeA, out[j].BridgeB)
	})
	return out
}

func (t *ConflictTable) Count() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return len(t.rules)
}
