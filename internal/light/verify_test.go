package light

import (
	"sync"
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

type verifyCountingDim struct {
	mu    sync.Mutex
	calls int
}

func (d *verifyCountingDim) Apply(group string, level int) error {
	d.mu.Lock()
	d.calls++
	d.mu.Unlock()
	return nil
}

func (d *verifyCountingDim) Calls() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.calls
}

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

func TestDuplicateDimCommandIgnored(t *testing.T) {
	dimmer := &verifyCountingDim{}
	s := verifyNewService(&verifyTestSwitch{}, dimmer)
	verifyRegisterCircuit(s, "L1", "G1")
	verifyAutoConfirmLevel(s, "L1", 15*time.Millisecond, true)
	if err := s.SetLevel("L1", 80, "dup-1"); err != nil {
		t.Fatalf("first dim: %v", err)
	}
	if err := s.SetLevel("L1", 80, "dup-1"); err != nil {
		t.Fatalf("duplicate dim should be ignored: %v", err)
	}
	if got := dimmer.Calls(); got != 1 {
		t.Fatalf("duplicate dim command executed %d times, want 1", got)
	}
}
