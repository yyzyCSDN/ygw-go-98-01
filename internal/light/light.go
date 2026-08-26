package light

import (
	"sync"
	"time"

	"streetlighting/internal/group"
	"streetlighting/internal/model"
	"streetlighting/internal/record"
)

type PowerSwitch interface {
	Trip(id string) error
	Close(id string) error
}

type Dimmer interface {
	Apply(group string, level int) error
}

type Recorder interface {
	Append(entry record.Entry) error
	Release() error
}

type Bus interface {
	Publish(topic string, payload any)
}

type Dependencies struct {
	Switch   PowerSwitch
	Gate     group.Gate
	Dim      Dimmer
	Recorder Recorder
	Bus      Bus
}

type Circuit struct {
	ID        string
	Group     string
	Level     int
	State     model.State
	Faulted   bool
	Local     bool
	Position  bool
	Applying  bool
	Seq       uint64
	CommandID string
}

func (c *Circuit) View() model.CircuitView {
	return model.CircuitView{
		ID:       c.ID,
		Group:    c.Group,
		Level:    c.Level,
		State:    c.State,
		Faulted:  c.Faulted,
		Local:    c.Local,
		Position: c.Position,
		Applying: c.Applying,
		Seq:      c.Seq,
	}
}

type Service struct {
	mu           sync.Mutex
	circuits     map[string]*Circuit
	gate         group.Gate
	dimmer       Dimmer
	recorder     Recorder
	bus          Bus
	sw           PowerSwitch
	timeout      time.Duration
	pending      map[string]chan bool
	positionWait map[string]chan bool
	seq          uint64
	persisted    []model.CircuitView
}

func NewService(deps Dependencies) *Service {
	return &Service{
		circuits:     make(map[string]*Circuit),
		gate:         deps.Gate,
		dimmer:       deps.Dim,
		recorder:     deps.Recorder,
		bus:          deps.Bus,
		sw:           deps.Switch,
		timeout:      2 * time.Second,
		pending:      make(map[string]chan bool),
		positionWait: make(map[string]chan bool),
	}
}

func (s *Service) SetTimeout(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.timeout = d
}

func (s *Service) Register(c model.CircuitView) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if c.ID == "" || c.Group == "" {
		return model.ErrInvalid
	}
	if _, ok := s.circuits[c.ID]; ok {
		return model.ErrExists
	}
	s.circuits[c.ID] = &Circuit{
		ID:    c.ID,
		Group: c.Group,
		Level: c.Level,
		State: model.StateOff,
		Seq:   c.Seq,
	}
	if s.gate != nil {
		s.gate.Register(c)
	}
	return nil
}

func (s *Service) State(id string) (model.CircuitView, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.circuits[id]
	if !ok {
		return model.CircuitView{}, false
	}
	return c.View(), true
}

func (s *Service) Circuits() []model.CircuitView {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]model.CircuitView, 0, len(s.circuits))
	for _, c := range s.circuits {
		out = append(out, c.View())
	}
	return out
}

func (s *Service) Restore(views []model.CircuitView) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.persisted = append([]model.CircuitView(nil), views...)
	return nil
}

func (s *Service) Persisted() []model.CircuitView {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]model.CircuitView(nil), s.persisted...)
}

func (s *Service) live(id string) (model.CircuitView, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.circuits[id]
	if !ok {
		return model.CircuitView{}, false
	}
	return c.View(), true
}
