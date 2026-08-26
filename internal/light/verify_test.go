package light

import (
	"testing"
	"time"

	"streetlighting/internal/event"
	"streetlighting/internal/group"
	"streetlighting/internal/model"
	"streetlighting/internal/record"
)

type verifyTestSwitch struct {
	closed chan string
}

func (t *verifyTestSwitch) Trip(id string) error { return nil }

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

func TestPositionConfirmTimeoutNotSuccess(t *testing.T) {
	sw := &verifyTestSwitch{closed: make(chan string, 1)}
	s := verifyNewService(sw, verifySilentDim{})
	verifyRegisterCircuit(s, "L1", "G1")
	s.SetTimeout(40 * time.Millisecond)
	done := make(chan error, 1)
	go func() { done <- s.PowerOn("L1") }()
	<-sw.closed
	err := <-done
	if err == nil {
		t.Fatalf("position confirm timeout must not be treated as success")
	}
	view, _ := s.State("L1")
	if view.State == model.StateOn {
		t.Fatalf("not-in-position circuit recorded as on")
	}
	if view.Position {
		t.Fatalf("not-in-position circuit recorded as confirmed")
	}
}
