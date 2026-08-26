package alarm

import (
	"time"
)

func (m *Manager) OpenCritical(window time.Duration) []Event {
	m.mu.Lock()
	defer m.mu.Unlock()
	cutoff := time.Now().Add(-window).Unix()
	out := make([]Event, 0)
	for _, ev := range m.history {
		if ev.Timestamp >= cutoff && ev.Severity >= SeverityCritical {
			out = append(out, ev)
		}
	}
	return out
}
