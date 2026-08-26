package leak

import (
	"time"
)

type TripRecord struct {
	Circuit string `json:"circuit"`
	At      string `json:"at"`
}

func (p *Protect) RecordTrip(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.history = append(p.history, TripRecord{Circuit: id, At: time.Now().Format("15:04:05")})
}

func (p *Protect) History() []TripRecord {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]TripRecord, len(p.history))
	copy(out, p.history)
	return out
}
