package group

func (p *Policy) CanPowerOn(group string, live LiveFunc) bool {
	ids := p.membersOf(group)
	for _, id := range ids {
		// Prefer the live view so a freshly reported fault blocks the group
		// immediately instead of waiting for the cached fault flag to catch up.
		if live != nil {
			if view, ok := live(id); ok {
				if view.Faulted || view.Local {
					return false
				}
				continue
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
