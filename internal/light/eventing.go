package light

import (
	"streetlighting/internal/model"
)

func (s *Service) ApplyEvent(ev model.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.circuits[ev.Circuit]
	if c == nil {
		return model.ErrNotFound
	}
	c.Seq = ev.Seq
	c.State = ev.State
	c.Level = ev.Level
	c.Position = ev.Position
	c.Faulted = ev.Faulted
	c.Local = ev.Local
	return nil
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
