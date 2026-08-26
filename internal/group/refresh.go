package group

func (p *Policy) RefreshAll(live LiveFunc) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if live == nil {
		return
	}
	for id := range p.state {
		view, ok := live(id)
		if !ok {
			continue
		}
		p.state[id] = view.State
		p.faulted[id] = view.Faulted
		p.local[id] = view.Local
		p.seq[id] = view.Seq
	}
}

func (p *Policy) Members(group string) []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.members[group]...)
}
