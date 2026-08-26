package fault

import (
	"sync"
)

type History struct {
	mu   sync.Mutex
	ids  []string
	seen map[string]bool
}

func NewHistory() *History {
	return &History{ids: make([]string, 0), seen: make(map[string]bool)}
}

func (h *History) Add(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.seen[id] {
		return
	}
	h.seen[id] = true
	h.ids = append(h.ids, id)
}

func (h *History) List() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]string, len(h.ids))
	copy(out, h.ids)
	return out
}
