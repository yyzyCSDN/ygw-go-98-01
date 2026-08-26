package light

import (
	"errors"
	"testing"
	"time"

	"streetlighting/internal/event"
	"streetlighting/internal/group"
	"streetlighting/internal/model"
	"streetlighting/internal/record"
)

type verifyTestSwitch struct {
	tripErr error
	closed  chan string
}

func (t *verifyTestSwitch) Trip(id string) error {
	return t.tripErr
}

func (t *verifyTestSwitch) Close(id string) error {
	if t.closed != nil {
		t.closed <- id
	}
	return nil
}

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

func TestPowerCutFailureNotShownAsSuccess(t *testing.T) {
	sw := &verifyTestSwitch{tripErr: errors.New("trip actuator failure")}
	s := verifyNewService(sw, verifySilentDim{})
	verifyRegisterCircuit(s, "L1", "G1")
	s.mu.Lock()
	s.circuits["L1"].State = model.StateOn
	s.mu.Unlock()
	if err := s.PowerCut("L1"); err == nil {
		t.Fatalf("power cut failure must be propagated, not shown as success")
	}
	view, ok := s.State("L1")
	if !ok {
		t.Fatalf("missing circuit")
	}
	if view.State == model.StateOff {
		t.Fatalf("circuit must not be recorded as off when the trip action failed")
	}
}
