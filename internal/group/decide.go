package group

import (
	"streetlighting/internal/model"
)

func (p *Policy) CanPowerOn(group string, live LiveFunc) bool {
	ids := p.membersOf(group)
	for _, id := range ids {
		view, ok := p.freshView(id, live)
		if ok && view.Faulted {
			return false
		}
		p.mu.Lock()
		faulted := p.faulted[id]
		local := p.local[id]
		p.mu.Unlock()
		if faulted || local {
			return false
		}
	}
	return true
}

func (p *Policy) CanRestore(group string, live LiveFunc) bool {
	ids := p.membersOf(group)
	for _, id := range ids {
		view, ok := p.freshView(id, live)
		if ok && view.Faulted {
			return false
		}
		p.mu.Lock()
		local := p.local[id]
		p.mu.Unlock()
		if local {
			return false
		}
	}
	return true
}

func (p *Policy) CanDim(group string, live LiveFunc) bool {
	ids := p.membersOf(group)
	for _, id := range ids {
		view, ok := p.freshView(id, live)
		if ok && view.Applying {
			return false
		}
		p.mu.Lock()
		applying := p.dimming[group]
		p.mu.Unlock()
		if applying {
			return false
		}
	}
	return true
}

func (p *Policy) freshView(id string, live LiveFunc) (model.CircuitView, bool) {
	if live == nil {
		return model.CircuitView{}, false
	}
	return live(id)
}

func (p *Policy) membersOf(group string) []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.members[group]...)
}
