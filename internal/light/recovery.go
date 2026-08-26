package light

import (
	"time"

	"streetlighting/internal/model"
)

func (s *Service) Recover() error {
	s.mu.Lock()
	views := make([]model.CircuitView, 0, len(s.circuits))
	for _, c := range s.circuits {
		views = append(views, c.View())
	}
	seq := s.seq
	s.mu.Unlock()
	s.refreshGate()
	s.publishRecovery(views)
	s.publish(model.Event{
		Action:    "recovery",
		State:     model.StateOn,
		Seq:       seq,
		Timestamp: time.Now().Unix(),
	})
	return s.recordChange("recovery", "state_rebuilt")
}

func (s *Service) refreshGate() {
	if s.gate != nil {
		s.gate.RefreshAll(s.live)
	}
}
