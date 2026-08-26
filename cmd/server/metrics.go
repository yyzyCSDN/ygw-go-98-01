package main

import (
	"sync"
)

type metrics struct {
	mu     sync.Mutex
	counts map[string]int
}

func newMetrics() *metrics {
	return &metrics{counts: make(map[string]int)}
}

func (m *metrics) inc(action string) {
	m.mu.Lock()
	m.counts[action]++
	m.mu.Unlock()
}

func (m *metrics) snapshot() map[string]int {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]int, len(m.counts))
	for action, count := range m.counts {
		out[action] = count
	}
	return out
}
