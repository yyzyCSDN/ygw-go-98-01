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

func verifyAutoConfirmLevel(s *Service, id string, delay time.Duration, ok bool) {
	go func() {
		time.Sleep(delay)
		_ = s.ConfirmLevel(id, ok)
	}()
}

func TestDimWaitCancelledOnTimeout(t *testing.T) {
	s := verifyNewService(&verifyTestSwitch{}, verifySilentDim{})
	verifyRegisterCircuit(s, "L1", "G1")
	s.SetTimeout(40 * time.Millisecond)
	if err := s.SetLevel("L1", 80, "cmd-1"); err == nil {
		t.Fatalf("silent dim must time out")
	}
	view, _ := s.State("L1")
	if view.Applying {
		t.Fatalf("dim wait still applying after timeout")
	}
	if view.State == model.StateDimming {
		t.Fatalf("circuit stuck in dimming after timeout")
	}
	verifyAutoConfirmLevel(s, "L1", 15*time.Millisecond, true)
	if err := s.SetLevel("L1", 60, "cmd-2"); err != nil {
		t.Fatalf("re-dispatch blocked after timeout: %v", err)
	}
	view, _ = s.State("L1")
	if view.Level != 60 || view.State != model.StateOn {
		t.Fatalf("re-dispatch did not apply: %+v", view)
	}
}
