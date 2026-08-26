package leak

func (p *Protect) Tripped() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]string, 0)
	for id, state := range p.states {
		if state == "tripped" {
			out = append(out, id)
		}
	}
	return out
}

func (p *Protect) Count() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.states)
}
