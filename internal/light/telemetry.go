package light

import (
	"streetlighting/internal/model"
)

type Telemetry struct {
	Total    int `json:"total"`
	On       int `json:"on"`
	Off      int `json:"off"`
	Faulted  int `json:"faulted"`
	Local    int `json:"local"`
	Dimming  int `json:"dimming"`
	AvgLevel int `json:"avg_level"`
}

func (s *Service) Telemetry() Telemetry {
	s.mu.Lock()
	defer s.mu.Unlock()
	var telemetry Telemetry
	levelSum := 0
	levelCount := 0
	for _, c := range s.circuits {
		telemetry.Total++
		switch c.State {
		case model.StateOn:
			telemetry.On++
		case model.StateOff:
			telemetry.Off++
		case model.StateDimming:
			telemetry.Dimming++
		case model.StateFault:
			telemetry.Faulted++
		}
		if c.Faulted {
			telemetry.Faulted++
		}
		if c.Local {
			telemetry.Local++
		}
		levelSum += c.Level
		levelCount++
	}
	if levelCount > 0 {
		telemetry.AvgLevel = levelSum / levelCount
	}
	return telemetry
}

func (s *Service) GroupIDs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	seen := make(map[string]struct{})
	out := make([]string, 0)
	for _, c := range s.circuits {
		if _, ok := seen[c.Group]; ok {
			continue
		}
		seen[c.Group] = struct{}{}
		out = append(out, c.Group)
	}
	return out
}
