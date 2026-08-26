package group

import (
	"sync"

	"streetlighting/internal/model"
)

type Policy struct {
	mu       sync.Mutex
	members  map[string][]string
	state    map[string]model.State
	local    map[string]bool
	faulted  map[string]bool
	dimming  map[string]bool
	commands map[string]string
	seq      map[string]uint64
}

func NewPolicy() *Policy {
	return &Policy{
		members:  make(map[string][]string),
		state:    make(map[string]model.State),
		local:    make(map[string]bool),
		faulted:  make(map[string]bool),
		dimming:  make(map[string]bool),
		commands: make(map[string]string),
		seq:      make(map[string]uint64),
	}
}

func (p *Policy) Register(c model.CircuitView) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.members[c.Group] = append(p.members[c.Group], c.ID)
	p.state[c.ID] = c.State
	p.local[c.ID] = c.Local
	p.faulted[c.ID] = c.Faulted
	p.seq[c.ID] = c.Seq
}

func (p *Policy) NoteState(id string, st model.State, live LiveFunc) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if live == nil {
		p.state[id] = st
		return
	}
	view, ok := live(id)
	if !ok {
		p.state[id] = st
		return
	}
	if st == model.StateOff && view.State != model.StateOff {
		return
	}
	if st == model.StateOn && view.State != model.StateOn && !view.Position {
		return
	}
	p.state[id] = st
}

func (p *Policy) NoteLocal(id string, local bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.local[id] = local
}

func (p *Policy) NoteFault(id string, faulted bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.faulted[id] = faulted
}

func (p *Policy) NoteDim(group string, applying bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.dimming[group] = applying
}

func (p *Policy) NoteCommand(group string, cmd string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.commands[group] = cmd
}

func (p *Policy) IsCommand(group string, cmd string) bool {
	if cmd == "" {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.commands[group] == cmd
}

func (p *Policy) NoteEvent(ev model.Event) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if ev.Seq <= p.seq[ev.Circuit] {
		return
	}
	p.seq[ev.Circuit] = ev.Seq
	p.state[ev.Circuit] = ev.State
	p.faulted[ev.Circuit] = ev.Faulted
	p.local[ev.Circuit] = ev.Local
}

func (p *Policy) GroupState(id string) model.State {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.state[id]
}
