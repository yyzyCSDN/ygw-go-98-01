package light

import (
	"streetlighting/internal/model"
)

func (s *Service) ApplyEvent(ev model.Event) error {
	s.mu.Lock()
	c := s.circuits[ev.Circuit]
	if c == nil {
		s.mu.Unlock()
		return model.ErrNotFound
	}
	if ev.Seq <= c.Seq {
		s.mu.Unlock()
		return nil
	}
	applied := s.applyEventLocked(c, ev)
	s.mu.Unlock()
	if applied && s.gate != nil {
		s.gate.NoteEvent(ev)
	}
	return nil
}

func (s *Service) applyEventLocked(c *Circuit, ev model.Event) bool {
	c.Seq = ev.Seq
	c.State = ev.State
	c.Level = ev.Level
	c.Position = ev.Position
	c.Faulted = ev.Faulted
	c.Local = ev.Local
	return true
}

func (s *Service) publish(ev model.Event) {
	if s.bus == nil {
		return
	}
	s.bus.Publish(model.TopicCircuit, ev)
}

func (s *Service) publishRecovery(views []model.CircuitView) {
	if s.bus == nil {
		return
	}
	s.bus.Publish(model.TopicRecovery, views)
}
