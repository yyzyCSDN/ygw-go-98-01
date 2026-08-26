package group

import (
	"sort"
)

func (p *Policy) Reconcile(live LiveFunc) []string {
	p.mu.Lock()
	ids := make([]string, 0, len(p.state))
	for id := range p.state {
		ids = append(ids, id)
	}
	p.mu.Unlock()
	changed := make([]string, 0)
	for _, id := range ids {
		if live == nil {
			continue
		}
		view, ok := live(id)
		if !ok {
			continue
		}
		p.mu.Lock()
		sameState := p.state[id] == view.State
		sameFault := p.faulted[id] == view.Faulted
		sameLocal := p.local[id] == view.Local
		p.mu.Unlock()
		if !sameState || !sameFault || !sameLocal {
			p.NoteState(id, view.State, live)
			p.NoteFault(id, view.Faulted)
			p.NoteLocal(id, view.Local)
			changed = append(changed, id)
		}
	}
	sort.Strings(changed)
	return changed
}
