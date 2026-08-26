package alarm

import (
	"sync"
	"time"
)

type Dispatcher interface {
	Dispatch(ev Event)
}

type Manager struct {
	mu         sync.Mutex
	history    []Event
	dispatcher Dispatcher
}

func NewManager(dispatcher Dispatcher) *Manager {
	return &Manager{dispatcher: dispatcher}
}

func (m *Manager) Raise(kind string, severity int, circuit string) {
	m.Evaluate(kind, circuit, Severity(severity))
}

func (m *Manager) Evaluate(kind string, circuit string, severity Severity) Event {
	ev := Event{Circuit: circuit, Kind: kind, Severity: severity, Timestamp: time.Now().Unix()}
	m.mu.Lock()
	m.history = append(m.history, ev)
	m.mu.Unlock()
	if m.dispatcher != nil {
		m.dispatcher.Dispatch(ev)
	}
	return ev
}

func (m *Manager) History() []Event {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Event, len(m.history))
	copy(out, m.history)
	return out
}

func (m *Manager) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.history)
}

func (m *Manager) Recent(n int) []Event {
	m.mu.Lock()
	defer m.mu.Unlock()
	if n <= 0 || n > len(m.history) {
		n = len(m.history)
	}
	out := make([]Event, n)
	copy(out, m.history[len(m.history)-n:])
	return out
}
