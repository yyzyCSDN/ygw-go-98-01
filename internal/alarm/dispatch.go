package alarm

import (
	"sync"
)

type Fanout struct {
	mu    sync.Mutex
	sinks []func(Event)
}

func NewFanout() *Fanout {
	return &Fanout{}
}

func (f *Fanout) Add(sink func(Event)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sinks = append(f.sinks, sink)
}

func (f *Fanout) Dispatch(ev Event) {
	f.mu.Lock()
	sinks := append([]func(Event){}, f.sinks...)
	f.mu.Unlock()
	for _, sink := range sinks {
		sink(ev)
	}
}
