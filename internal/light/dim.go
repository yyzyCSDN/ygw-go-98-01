package light

import (
	"time"

	"streetlighting/internal/model"
)

func (s *Service) SetLevel(id string, level int, commandID string) error {
	if level < 0 || level > 100 {
		return model.ErrInvalid
	}
	s.mu.Lock()
	c := s.circuits[id]
	if c == nil {
		s.mu.Unlock()
		return model.ErrNotFound
	}
	if s.isDuplicateLocked(c, level, commandID) {
		s.mu.Unlock()
		return nil
	}
	groupName := c.Group
	if s.gate != nil && s.gate.IsCommand(groupName, commandID) {
		s.mu.Unlock()
		return nil
	}
	if c.Applying {
		s.mu.Unlock()
		return model.ErrDimBusy
	}
	ch := make(chan bool, 1)
	s.pending[id] = ch
	c.State = model.StateDimming
	c.Applying = true
	s.seq++
	c.Seq = s.seq
	s.mu.Unlock()
	if s.gate != nil {
		s.gate.NoteDim(groupName, true)
		s.gate.NoteCommand(groupName, commandID)
	}
	if s.dimmer != nil {
		if err := s.dimmer.Apply(groupName, level); err != nil {
			s.abortDim(id, groupName)
			return err
		}
	}
	select {
	case ok := <-ch:
		if !ok {
			s.abortDim(id, groupName)
			return model.ErrDimRejected
		}
		return s.finishDim(id, groupName, level, commandID)
	case <-time.After(s.timeout):
		s.cancelDim(id, groupName)
		s.publish(model.Event{
			Circuit: id,
			Group:   groupName,
			Action:  "dim_timeout",
			State:   model.StateOn,
			Seq:     s.currentSeq(),
		})
		return model.ErrDimTimeout
	}
}

func (s *Service) isDuplicateLocked(c *Circuit, level int, commandID string) bool {
	return c.CommandID == commandID && c.Level == level
}

func (s *Service) abortDim(id string, groupName string) {
	s.mu.Lock()
	c := s.circuits[id]
	if c != nil {
		delete(s.pending, id)
		c.Applying = false
		c.State = model.StateOn
	}
	s.mu.Unlock()
	if s.gate != nil {
		s.gate.NoteDim(groupName, false)
	}
}

func (s *Service) cancelDim(id string, groupName string) {
	s.mu.Lock()
	c := s.circuits[id]
	if c != nil {
		delete(s.pending, id)
		c.Applying = false
		c.State = model.StateOn
	}
	s.mu.Unlock()
	if s.gate != nil {
		s.gate.NoteState(id, model.StateOn, s.live)
		s.gate.NoteDim(groupName, false)
	}
}

func (s *Service) finishDim(id string, groupName string, level int, commandID string) error {
	s.mu.Lock()
	c := s.circuits[id]
	if c != nil {
		delete(s.pending, id)
		c.Applying = false
		c.State = model.StateOn
		c.Level = level
		c.CommandID = commandID
		s.nextSeqLocked()
		c.Seq = s.seq
	}
	seq := s.seq
	s.mu.Unlock()
	if s.gate != nil {
		s.gate.NoteState(id, model.StateOn, s.live)
		s.gate.NoteDim(groupName, false)
	}
	s.publish(model.Event{
		Circuit: id,
		Group:   groupName,
		Action:  "dim",
		State:   model.StateOn,
		Level:   level,
		Seq:     seq,
	})
	return s.recordChange("dim", id)
}

func (s *Service) currentSeq() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.seq
}
