package light

import (
	"streetlighting/internal/model"
)

func (s *Service) ConfirmPosition(id string, ok bool) error {
	s.mu.Lock()
	ch, found := s.positionWait[id]
	s.mu.Unlock()
	if !found {
		return model.ErrNoPending
	}
	ch <- ok
	return nil
}

func (s *Service) ConfirmLevel(id string, ok bool) error {
	s.mu.Lock()
	ch, found := s.pending[id]
	s.mu.Unlock()
	if !found {
		return model.ErrNoPending
	}
	ch <- ok
	return nil
}
