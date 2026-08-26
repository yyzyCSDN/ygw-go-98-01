package light

import (
	"fmt"
	"strings"

	"streetlighting/internal/model"
)

func (s *Service) DispatchOn(group string) (int, error) {
	ids := s.memberIDs(group)
	success := 0
	var failures []string
	for _, id := range ids {
		if err := s.PowerOn(id); err != nil {
			failures = append(failures, id)
			continue
		}
		success++
	}
	if len(failures) > 0 {
		return success, fmt.Errorf("dispatch on partial: %s", strings.Join(failures, ","))
	}
	return success, nil
}

func (s *Service) DispatchOff(group string) (int, error) {
	ids := s.memberIDs(group)
	success := 0
	var failures []string
	for _, id := range ids {
		if err := s.PowerOff(id); err != nil {
			failures = append(failures, id)
			continue
		}
		success++
	}
	if len(failures) > 0 {
		return success, fmt.Errorf("dispatch off partial: %s", strings.Join(failures, ","))
	}
	return success, nil
}

func (s *Service) DispatchDim(group string, level int, commandID string) (int, error) {
	ids := s.memberIDs(group)
	success := 0
	var failures []string
	for _, id := range ids {
		if err := s.SetLevel(id, level, commandID); err != nil {
			failures = append(failures, id)
			continue
		}
		success++
	}
	if len(failures) > 0 {
		return success, fmt.Errorf("dispatch dim partial: %s", strings.Join(failures, ","))
	}
	return success, nil
}

func (s *Service) memberIDs(group string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, 0)
	for _, c := range s.circuits {
		if c.Group == group {
			out = append(out, c.ID)
		}
	}
	return out
}

func (s *Service) ApplyPlan(events []model.Event) int {
	applied := 0
	for _, ev := range events {
		if err := s.ApplyEvent(ev); err == nil {
			applied++
		}
	}
	return applied
}
