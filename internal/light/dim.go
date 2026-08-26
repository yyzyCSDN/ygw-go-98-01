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
			s.mu.Lock()
			delete(s.pending, id)
			c.Applying = false
			c.State = model.StateOn
			s.mu.Unlock()
			if s.gate != nil {
				s.gate.NoteDim(groupName, false)
			}
			return err
		}
	}
	select {
	case ok := <-ch:
		s.mu.Lock()
		delete(s.pending, id)
		c.Applying = false
		if !ok {
			c.State = model.StateOn
			s.mu.Unlock()
			if s.gate != nil {
				s.gate.NoteDim(groupName, false)
			}
			return model.ErrDimRejected
		}
		c.State = model.StateOn
		c.Level = level
		c.CommandID = commandID
		s.seq++
		c.Seq = s.seq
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
	case <-time.After(s.timeout):
		// 回路未在超时窗口内应答：收尾流程并复位，避免停在执行中导致后续指令排队阻塞。
		s.mu.Lock()
		delete(s.pending, id)
		c.Applying = false
		c.State = model.StateOn
		seq := s.nextSeqLocked()
		c.Seq = seq
		s.mu.Unlock()
		if s.gate != nil {
			s.gate.NoteState(id, model.StateOn, s.live)
			s.gate.NoteDim(groupName, false)
		}
		s.publish(model.Event{
			Circuit: id,
			Group:   groupName,
			Action:  "dim_timeout",
			State:   model.StateOn,
			Seq:     seq,
		})
		_ = s.recordChange("dim_timeout", id)
		return model.ErrDimTimeout
	}
}

func (s *Service) isDuplicateLocked(c *Circuit, level int, commandID string) bool {
	return c.CommandID == commandID && c.Level == level
}
