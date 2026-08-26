package light

import (
	"streetlighting/internal/model"
)

func (s *Service) MarkFault(id string) error {
	s.mu.Lock()
	c := s.circuits[id]
	if c == nil {
		s.mu.Unlock()
		return model.ErrNotFound
	}
	if c.Faulted {
		s.mu.Unlock()
		return nil
	}
	c.Faulted = true
	c.State = model.StateFault
	c.Applying = false
	c.Position = false
	seq := s.nextSeqLocked()
	c.Seq = seq
	groupName := c.Group
	s.mu.Unlock()
	s.syncFaultState(id, true, model.StateFault)
	s.publish(model.Event{
		Circuit: id,
		Group:   groupName,
		Action:  "fault",
		State:   model.StateFault,
		Faulted: true,
		Seq:     seq,
	})
	return s.recordChange("fault", id)
}

func (s *Service) ClearFault(id string) error {
	s.mu.Lock()
	c := s.circuits[id]
	if c == nil {
		s.mu.Unlock()
		return model.ErrNotFound
	}
	if !c.Faulted {
		s.mu.Unlock()
		return nil
	}
	c.Faulted = false
	c.State = model.StateOff
	seq := s.nextSeqLocked()
	c.Seq = seq
	groupName := c.Group
	s.mu.Unlock()
	s.syncFaultState(id, false, model.StateOff)
	s.publish(model.Event{
		Circuit: id,
		Group:   groupName,
		Action:  "clear_fault",
		State:   model.StateOff,
		Faulted: false,
		Seq:     seq,
	})
	return s.recordChange("clear_fault", id)
}

func (s *Service) syncFaultState(id string, faulted bool, st model.State) {
	if s.gate == nil {
		return
	}
	s.gate.NoteFault(id, faulted)
	s.gate.NoteState(id, st, s.live)
}
