package leak

import (
	"sync"
)

type PowerCutter interface {
	PowerCut(id string) error
}

type AlarmRaiser interface {
	Raise(kind string, severity int, circuit string)
}

type Protect struct {
	mu      sync.Mutex
	states  map[string]string
	history []TripRecord
	cutter  PowerCutter
	alarm   AlarmRaiser
}

func New(cutter PowerCutter, alarm AlarmRaiser) *Protect {
	return &Protect{
		states:  make(map[string]string),
		history: make([]TripRecord, 0),
		cutter:  cutter,
		alarm:   alarm,
	}
}

func (p *Protect) Arm(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.states[id] = "armed"
}

func (p *Protect) TriggerPowerOff(id string) error {
	p.mu.Lock()
	p.states[id] = "tripped"
	p.mu.Unlock()
	if err := p.cutter.PowerCut(id); err != nil {
		p.mu.Lock()
		p.states[id] = "armed"
		p.mu.Unlock()
		if p.alarm != nil {
			p.alarm.Raise("leak", 3, id)
		}
		return err
	}
	p.RecordTrip(id)
	return nil
}

func (p *Protect) State(id string) string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.states[id]
}

func (p *Protect) Clear(id string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.states[id] = "armed"
	return nil
}
