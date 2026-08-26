package light

import (
	"time"

	"streetlighting/internal/model"
)

func (s *Service) Recover() error {
	s.mu.Lock()
	for _, persisted := range s.persisted {
		if c, ok := s.circuits[persisted.ID]; ok {
			c.State = persisted.State
			c.Faulted = persisted.Faulted
			c.Level = persisted.Level
			c.Position = persisted.Position
			c.Local = persisted.Local
			c.Seq = persisted.Seq
		}
	}
	views := make([]model.CircuitView, 0, len(s.circuits))
	for _, c := range s.circuits {
		views = append(views, c.View())
	}
	seq := s.seq
	s.mu.Unlock()
	if s.gate != nil {
		s.gate.RefreshAll(s.live)
	}
	s.publishRecovery(views)
	s.publish(model.Event{
		Action:    "recovery",
		State:     model.StateOn,
		Seq:       seq,
		Timestamp: time.Now().Unix(),
	})
	return s.recordChange("recovery", "state_rebuilt")
}
