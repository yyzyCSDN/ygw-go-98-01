package light

import (
	"fmt"
	"time"

	"streetlighting/internal/model"
)

func (s *Service) PowerOn(id string) error {
	s.mu.Lock()
	c := s.circuits[id]
	if c == nil {
		s.mu.Unlock()
		return model.ErrNotFound
	}
	if c.Local {
		s.mu.Unlock()
		return model.ErrLocalHold
	}
	if c.Faulted {
		s.mu.Unlock()
		return model.ErrFaultBlocked
	}
	groupName := c.Group
	s.mu.Unlock()
	if s.gate != nil && !s.gate.CanPowerOn(groupName, s.live) {
		return model.ErrGateBlocked
	}
	return s.closeAndConfirm(id, groupName, "power_on")
}

func (s *Service) RestorePower(id string) error {
	s.mu.Lock()
	c := s.circuits[id]
	if c == nil {
		s.mu.Unlock()
		return model.ErrNotFound
	}
	if c.Local {
		s.mu.Unlock()
		return model.ErrLocalHold
	}
	if c.Faulted {
		s.mu.Unlock()
		return model.ErrFaultBlocked
	}
	groupName := c.Group
	s.mu.Unlock()
	if s.gate != nil && !s.gate.CanRestore(groupName, s.live) {
		return model.ErrGateBlocked
	}
	ch := make(chan bool, 1)
	s.mu.Lock()
	s.positionWait[id] = ch
	s.mu.Unlock()
	if s.sw == nil {
		s.mu.Lock()
		delete(s.positionWait, id)
		s.mu.Unlock()
		return model.ErrInvalid
	}
	if err := s.sw.Close(id); err != nil {
		s.mu.Lock()
		delete(s.positionWait, id)
		s.mu.Unlock()
		return err
	}
	var confirmed bool
	select {
	case confirmed = <-ch:
	case <-time.After(s.timeout):
		s.mu.Lock()
		delete(s.positionWait, id)
		s.mu.Unlock()
		return model.ErrPositionTimeout
	}
	if !confirmed {
		return model.ErrPositionRejected
	}
	return s.commitOn(id, groupName, "restore")
}

func (s *Service) closeAndConfirm(id string, groupName string, action string) error {
	ch := make(chan bool, 1)
	s.mu.Lock()
	s.positionWait[id] = ch
	s.mu.Unlock()
	if s.sw == nil {
		s.mu.Lock()
		delete(s.positionWait, id)
		s.mu.Unlock()
		return model.ErrInvalid
	}
	if err := s.sw.Close(id); err != nil {
		s.mu.Lock()
		delete(s.positionWait, id)
		s.mu.Unlock()
		return err
	}
	var confirmed bool
	select {
	case confirmed = <-ch:
	case <-time.After(s.timeout):
		s.mu.Lock()
		delete(s.positionWait, id)
		s.mu.Unlock()
		return model.ErrPositionTimeout
	}
	if !confirmed {
		return model.ErrPositionRejected
	}
	return s.commitOn(id, groupName, action)
}

func (s *Service) commitOn(id string, groupName string, action string) error {
	s.mu.Lock()
	c := s.circuits[id]
	if c == nil {
		s.mu.Unlock()
		return model.ErrNotFound
	}
	c.State = model.StateOn
	c.Position = true
	seq := s.nextSeqLocked()
	c.Seq = seq
	s.mu.Unlock()
	if s.gate != nil {
		s.gate.NoteState(id, model.StateOn, s.live)
	}
	s.publish(model.Event{
		Circuit:  id,
		Group:    groupName,
		Action:   action,
		State:    model.StateOn,
		Position: true,
		Seq:      seq,
	})
	return s.recordChange(action, id)
}

func (s *Service) PowerOff(id string) error {
	return s.powerOffInternal(id, "power_off")
}

func (s *Service) PowerCut(id string) error {
	return s.powerOffInternal(id, "power_cut")
}

func (s *Service) powerOffInternal(id string, action string) error {
	s.mu.Lock()
	c := s.circuits[id]
	if c == nil {
		s.mu.Unlock()
		return model.ErrNotFound
	}
	if c.State == model.StateOff {
		s.mu.Unlock()
		return nil
	}
	groupName := c.Group
	s.mu.Unlock()
	if err := s.tripActuator(id, action); err != nil {
		s.notifyCutFailure(id, groupName, action, err)
		return err
	}
	return s.commitOff(id, groupName, action)
}

func (s *Service) tripActuator(id string, action string) error {
	if s.sw == nil {
		return model.ErrInvalid
	}
	if err := s.sw.Trip(id); err != nil {
		return fmt.Errorf("%s trip failed for circuit %s: %w", action, id, err)
	}
	return nil
}

func (s *Service) notifyCutFailure(id string, groupName string, action string, cause error) {
	seq := s.nextSeq()
	s.publish(model.Event{
		Circuit: id,
		Group:   groupName,
		Action:  action + "_failed",
		State:   model.StateOn,
		Seq:     seq,
	})
	_ = s.recordChange(action+"_failed", cause.Error())
}

func (s *Service) commitOff(id string, groupName string, action string) error {
	s.mu.Lock()
	c := s.circuits[id]
	if c == nil {
		s.mu.Unlock()
		return model.ErrNotFound
	}
	c.State = model.StateOff
	c.Applying = false
	c.Position = false
	seq := s.nextSeqLocked()
	c.Seq = seq
	s.mu.Unlock()
	if s.gate != nil {
		s.gate.NoteState(id, model.StateOff, s.live)
	}
	s.publish(model.Event{
		Circuit:  id,
		Group:    groupName,
		Action:   action,
		State:    model.StateOff,
		Position: false,
		Seq:      seq,
	})
	return s.recordChange(action, id)
}

func (s *Service) nextSeq() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.nextSeqLocked()
}

func (s *Service) nextSeqLocked() uint64 {
	s.seq++
	return s.seq
}
