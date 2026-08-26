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

func verifyMustPowerOn(t *testing.T, s *Service, sw *verifyTestSwitch, id string) {
	done := make(chan error, 1)
	go func() { done <- s.PowerOn(id) }()
	if sw.closed != nil {
		<-sw.closed
	}
	if err := s.ConfirmPosition(id, true); err != nil {
		t.Fatalf("confirm position: %v", err)
	}
	if err := <-done; err != nil {
		t.Fatalf("power on %s: %v", id, err)
	}
}

func TestRecoveryRebuildsFromLiveCircuitState(t *testing.T) {
	sw := &verifyTestSwitch{closed: make(chan string, 1)}
	s := verifyNewService(sw, verifySilentDim{})
	verifyRegisterCircuit(s, "L1", "G1")
	_ = s.Restore([]model.CircuitView{{ID: "L1", Group: "G1", State: model.StateFault, Faulted: true, Seq: 1}})
	verifyMustPowerOn(t, s, sw, "L1")
	if err := s.MarkFault("L1"); err != nil {
		t.Fatalf("mark fault: %v", err)
	}
	if err := s.ClearFault("L1"); err != nil {
		t.Fatalf("clear fault: %v", err)
	}
	if err := s.Recover(); err != nil {
		t.Fatalf("recover: %v", err)
	}
	view, _ := s.State("L1")
	if view.Faulted {
		t.Fatalf("recovered circuit marked faulted again after restart recovery")
	}
	if view.State == model.StateFault {
		t.Fatalf("recovered circuit stuck in fault state")
	}
}
