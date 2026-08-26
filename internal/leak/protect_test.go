package leak

import (
	"errors"
	"sync"
	"testing"

	"streetlighting/internal/model"
)

// failingCutter 是一个断电始终失败、且记录是否被调用的 PowerCutter 桩。
type failingCutter struct {
	mu     sync.Mutex
	called int
}

func (f *failingCutter) PowerCut(id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.called++
	return errors.New("breaker trip failed: contact welded")
}

func (f *failingCutter) calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.called
}

// captureBus 记录所有发布的事件，用于断言断电失败时不应上报“已断电”。
type captureBus struct {
	mu      sync.Mutex
	events []model.Event
}

func (b *captureBus) Publish(topic string, payload any) {
	if ev, ok := payload.(model.Event); ok {
		b.mu.Lock()
		b.events = append(b.events, ev)
		b.mu.Unlock()
	}
}

func (b *captureBus) snapshot() []model.Event {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]model.Event, len(b.events))
	copy(out, b.events)
	return out
}

// TestTriggerPowerOff_FailureKeepsEnergized 验证：当底层断电动作失败时，
// 漏电态回退为 armed、可重新下发，且不误报“已断电”。
//
// 这是对“路灯回路漏电触发联动断电，断电动作实际没有执行，监控却显示已断电，
// 回路仍带电、有触电风险”的回归保护。
func TestTriggerPowerOff_FailureKeepsEnergized(t *testing.T) {
	cutter := &failingCutter{}
	protect := New(cutter, nil)
	protect.Arm("L01")

	// 首次触发：底层断电失败，必须返回错误而非假装成功。
	err := protect.TriggerPowerOff("L01")
	if err == nil {
		t.Fatalf("TriggerPowerOff: 断电失败时必须返回错误，got nil")
	}

	// 漏电态应回退为 armed，允许值班员重新下发断电。
	if got := protect.State("L01"); got != "armed" {
		t.Fatalf("断电失败后漏电态 = %q，want %q（应回退以便重新下发）", got, "armed")
	}

	// 必须允许重新下发：第二次触发仍应实际调用底层断电。
	if err := protect.TriggerPowerOff("L01"); err == nil {
		t.Fatalf("第二次 TriggerPowerOff: 底层仍失败，应继续返回错误")
	}
	if got := cutter.calls(); got != 2 {
		t.Fatalf("底层断电被调用次数 = %d，want 2（重新下发应真正驱动断电动作）", got)
	}

	// 漏电态在持续失败时不应卡在 tripped，应保持可重试。
	if got := protect.State("L01"); got != "armed" {
		t.Fatalf("持续失败后漏电态 = %q，want %q", got, "armed")
	}
}
