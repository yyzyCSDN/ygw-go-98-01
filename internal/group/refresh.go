package group

func (p *Policy) RefreshAll(live LiveFunc) {
	return
}

func (p *Policy) Members(group string) []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.members[group]...)
}
