package light

import (
	"streetlighting/internal/model"
)

type Scenario struct {
	DuskHour   int `json:"dusk_hour"`
	DawnHour   int `json:"dawn_hour"`
	NightLevel int `json:"night_level"`
}

func (s *Service) ScenarioPlan(scenario Scenario, hour int) []model.Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	night := hour >= scenario.DuskHour || hour < scenario.DawnHour
	events := make([]model.Event, 0)
	for _, c := range s.circuits {
		nextLevel := c.Level
		nextState := c.State
		if night {
			if c.State == model.StateOff && !c.Faulted && !c.Local {
				nextState = model.StateOn
				nextLevel = scenario.NightLevel
			}
		} else {
			if c.State == model.StateOn && !c.Local {
				nextState = model.StateOff
			}
		}
		if nextState == c.State && nextLevel == c.Level {
			continue
		}
		events = append(events, model.Event{
			Circuit:  c.ID,
			Group:    c.Group,
			Action:   "scenario",
			State:    nextState,
			Level:    nextLevel,
			Position: nextState == model.StateOn,
			Seq:      c.Seq + 1,
		})
	}
	return events
}
