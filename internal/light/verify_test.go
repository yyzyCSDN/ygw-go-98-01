package light

import (
	"testing"
	"time"

	"streetlighting/internal/event"
	"streetlighting/internal/group"
	"streetlighting/internal/model"
	"streetlighting/internal/record"
)

type verifyTestSwitch struct{}

func (verifyTestSwitch) Trip(id string) error  { return nil }
func (verifyTestSwitch) Close(id string) error { return nil }

type verifySilentRecorder struct{}

func (verifySilentRecorder) Append(record.Entry) error { return nil }
func (verifySilentRecorder) Release() error            { return nil }

type verifySilentDim struct{}

func (verifySilentDim) Apply(group string, level int) error { return nil }

func verifyNewService(sw *verifyTestSwitch, dimmer Dimmer) *Service {
	policy := group.NewPolicy()
	svc := NewService(Dependencies{
		Switch:   sw,
		Gate:     policy,
		Dim:      dimmer,
		Recorder: verifySilentRecorder{},
		Bus:      event.New(),
	})
	svc.SetTimeout(300 * time.Millisecond)
	return svc
}

func verifyRegisterCircuit(s *Service, id string, groupName string) {
	if err := s.Register(model.CircuitView{ID: id, Group: groupName, Level: 100}); err != nil {
		panic(err)
	}
}

func TestStaleEventDoesNotOverrideNewState(t *testing.T) {
	s := verifyNewService(&verifyTestSwitch{}, verifySilentDim{})
	verifyRegisterCircuit(s, "L1", "G1")
	newer := model.Event{Circuit: "L1", Group: "G1", State: model.StateOn, Level: 90, Position: true, Seq: 10}
	stale := model.Event{Circuit: "L1", Group: "G1", State: model.StateOff, Level: 0, Seq: 5}
	if err := s.ApplyEvent(newer); err != nil {
		t.Fatalf("apply newer event: %v", err)
	}
	if err := s.ApplyEvent(stale); err != nil {
		t.Fatalf("apply stale event: %v", err)
	}
	view, _ := s.State("L1")
	if view.State != model.StateOn {
		t.Fatalf("stale event overrode newer state: %v", view.State)
	}
	if view.Level != 90 {
		t.Fatalf("stale event overrode newer level: %d", view.Level)
	}
}
