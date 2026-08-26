package group

func (p *Policy) CanPowerOn(group string, live LiveFunc) bool {
	ids := p.membersOf(group)
	for _, id := range ids {
		if live != nil {
			if view, ok := live(id); ok && view.Faulted {
				return false
			}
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
		if live != nil {
			if view, ok := live(id); ok && view.Faulted {
				return false
			}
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

func (p *Policy) CanDim(group string, live LiveFunc) bool {
	ids := p.membersOf(group)
	for _, id := range ids {
		if live != nil {
			if view, ok := live(id); ok && view.Applying {
				return false
			}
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

func (p *Policy) membersOf(group string) []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.members[group]...)
}
