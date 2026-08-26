package alarm

import (
	"time"
)

func (m *Manager) Deduped(kind string, circuit string, window time.Duration) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	cutoff := time.Now().Add(-window).Unix()
	for i := len(m.history) - 1; i >= 0; i-- {
		ev := m.history[i]
		if ev.Timestamp < cutoff {
			break
		}
		if ev.Kind == kind && ev.Circuit == circuit {
			return true
		}
	}
	return false
}
