package group

import (
	"testing"

	"streetlighting/internal/model"
)

// stubLive returns a LiveFunc backed by a map of circuit views.
func stubLive(views map[string]model.CircuitView) LiveFunc {
	return func(id string) (model.CircuitView, bool) {
		v, ok := views[id]
		return v, ok
	}
}

func TestCanPowerOnBlockedByLiveFault(t *testing.T) {
	p := NewPolicy()
	p.Register(model.CircuitView{ID: "L01", Group: "G1", State: model.StateOn})
	p.Register(model.CircuitView{ID: "L02", Group: "G1", State: model.StateOn})

	// Simulate a freshly reported fault on L01 only in the live view;
	// the cached fault flag has not been updated (mirrors MarkFault's path
	// before the gate's faulted cache catches up).
	live := stubLive(map[string]model.CircuitView{
		"L01": {ID: "L01", Group: "G1", State: model.StateFault, Faulted: true},
		"L02": {ID: "L02", Group: "G1", State: model.StateOn, Faulted: false},
	})

	if p.CanPowerOn("G1", live) {
		t.Fatalf("expected CanPowerOn to be blocked by live faulted circuit, got allowed")
	}
}

func TestCanPowerOnAllowedWhenNoFault(t *testing.T) {
	p := NewPolicy()
	p.Register(model.CircuitView{ID: "L01", Group: "G1", State: model.StateOff})
	p.Register(model.CircuitView{ID: "L02", Group: "G1", State: model.StateOff})

	live := stubLive(map[string]model.CircuitView{
		"L01": {ID: "L01", Group: "G1", State: model.StateOff, Faulted: false},
		"L02": {ID: "L02", Group: "G1", State: model.StateOff, Faulted: false},
	})

	if !p.CanPowerOn("G1", live) {
		t.Fatalf("expected CanPowerOn to allow healthy group")
	}
}

func TestCanPowerOnBlockedByLiveLocal(t *testing.T) {
	p := NewPolicy()
	p.Register(model.CircuitView{ID: "L01", Group: "G1", State: model.StateOff})
	p.Register(model.CircuitView{ID: "L02", Group: "G1", State: model.StateOff})

	live := stubLive(map[string]model.CircuitView{
		"L01": {ID: "L01", Group: "G1", State: model.StateOff, Local: true},
		"L02": {ID: "L02", Group: "G1", State: model.StateOff, Local: false},
	})

	if p.CanPowerOn("G1", live) {
		t.Fatalf("expected CanPowerOn to be blocked by live local circuit")
	}
}

func TestCanPowerOnFallsBackToCachedFlag(t *testing.T) {
	p := NewPolicy()
	p.Register(model.CircuitView{ID: "L01", Group: "G1", State: model.StateOff})
	// Mark L01 faulted via the gate's own note path (cached).
	p.NoteFault("L01", true)

	// No live func available — must consult the cached flag.
	if p.CanPowerOn("G1", nil) {
		t.Fatalf("expected CanPowerOn to be blocked by cached fault flag when live is nil")
	}
}
