package light

import (
	"streetlighting/internal/model"
)

func (s *Service) SetLocal(id string, local bool) error {
	s.mu.Lock()
	c := s.circuits[id]
	if c == nil {
		s.mu.Unlock()
		return model.ErrNotFound
	}
	c.Local = local
	if local {
		c.Applying = false
		c.Position = false
		c.State = model.StateOff
	}
	seq := s.nextSeqLocked()
	c.Seq = seq
	groupName := c.Group
	state := c.State
	s.mu.Unlock()
	s.syncLocalState(id, local, state)
	s.publish(model.Event{
		Circuit: id,
		Group:   groupName,
		Action:  "local",
		State:   state,
		Local:   local,
		Seq:     seq,
	})
	return s.recordChange("local", id)
}

func (s *Service) syncLocalState(id string, local bool, st model.State) {
	if s.gate == nil {
		return
	}
	s.gate.NoteLocal(id, local)
	s.gate.NoteState(id, st, s.live)
}
