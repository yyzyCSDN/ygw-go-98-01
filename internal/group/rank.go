package group

import (
	"sort"
)

func (p *Policy) RankedGroups() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]string, 0, len(p.members))
	for group := range p.members {
		out = append(out, group)
	}
	sort.Strings(out)
	return out
}
