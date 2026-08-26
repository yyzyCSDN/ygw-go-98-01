package light

import (
	"errors"
	"sync"
	"testing"

	"streetlighting/internal/group"
	"streetlighting/internal/model"
)

// stubSwitch 模拟开关分闸/合闸，可注入失败。
type stubSwitch struct {
	mu       sync.Mutex
	tripped  map[string]bool
	tripErr  error
	closeErr error
}

func newStubSwitch() *stubSwitch {
	return &stubSwitch{tripped: make(map[string]bool)}
}

func (s *stubSwitch) Trip(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.tripErr != nil {
		return s.tripErr
	}
	s.tripped[id] = true
	return nil
}

func (s *stubSwitch) Close(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closeErr != nil {
		return s.closeErr
	}
	s.tripped[id] = false
	return nil
}

func (s *stubSwitch) isTripped(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tripped[id]
}

// captureBus 记录发布到 circuit 主题的事件。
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

func (b *captureBus) offEvents() []model.Event {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]model.Event, 0)
	for _, ev := range b.events {
		if ev.State == model.StateOff {
			out = append(out, ev)
		}
	}
	return out
}

// newTestService 构造一个带桩开关、网关、事件总线的 Service，并注册一个处于“亮灯/带电”状态的回路。
func newTestService(sw *stubSwitch) (*Service, *captureBus) {
	bus := &captureBus{}
	s := NewService(Dependencies{
		Switch: sw,
		Gate:   group.NewPolicy(),
		Bus:    bus,
	})
	c := model.CircuitView{ID: "L01", Group: "G1", Level: 100, State: model.StateOn}
	if err := s.Register(c); err != nil {
		panic(err)
	}
	// 将回路置为亮灯带电状态，模拟路灯运行中漏电触发。
	mustSetOn(s, "L01")
	return s, bus
}

// mustSetOn 直接将回路状态置为 on，模拟点亮后的运行态。
func mustSetOn(s *Service, id string) {
	s.mu.Lock()
	c := s.circuits[id]
	if c == nil {
		s.mu.Unlock()
		panic("circuit not found")
	}
	c.State = model.StateOn
	c.Position = true
	s.mu.Unlock()
}

// TestPowerCut_TripFailureKeepsEnergized 是核心回归测试：
// 断电动作（开关分闸）失败时，回路状态必须保持“亮灯/带电”，
// 不得发布“已断电”事件，且必须允许重新下发断电。
func TestPowerCut_TripFailureKeepsEnergized(t *testing.T) {
	sw := newStubSwitch()
	sw.tripErr = errors.New("contact welded")
	s, bus := newTestService(sw)

	// 断电：底层分闸失败，PowerCut 必须返回错误而非假装成功。
	err := s.PowerCut("L01")
	if err == nil {
		t.Fatalf("PowerCut: 分闸失败时必须返回错误，got nil")
	}

	// 回路状态必须保持亮灯带电，不得误显示为已断电。
	view, ok := s.State("L01")
	if !ok {
		t.Fatalf("State: 回路消失")
	}
	if view.State == model.StateOff {
		t.Fatalf("PowerCut 失败后状态 = %q，want 非 off（回路仍带电，不得显示已断电）", view.State)
	}
	if !view.Position {
		t.Fatalf("PowerCut 失败后 Position = false，want true（合闸位置未变，回路仍带电）")
	}

	// 不得向监控上报“已断电”事件，否则会误显示已断电。
	if offs := bus.offEvents(); len(offs) != 0 {
		t.Fatalf("断电失败却发布了 %d 条 StateOff 事件（应为 0，避免监控误显示已断电）", len(offs))
	}

	// 必须允许值班员重新下发断电：清除故障注入，再次断电应成功。
	sw.tripErr = nil
	if err := s.PowerCut("L01"); err != nil {
		t.Fatalf("重新下发 PowerCut 应在分闸成功时返回 nil，got %v", err)
	}
	view, _ = s.State("L01")
	if view.State != model.StateOff {
		t.Fatalf("重新下发成功后状态 = %q，want %q", view.State, model.StateOff)
	}
	if !sw.isTripped("L01") {
		t.Fatalf("重新下发后开关应已分闸")
	}
}

// TestPowerCut_TripSuccessCommitsOff 验证正常路径：分闸成功时才标记已断电并上报。
func TestPowerCut_TripSuccessCommitsOff(t *testing.T) {
	sw := newStubSwitch()
	s, bus := newTestService(sw)

	if err := s.PowerCut("L01"); err != nil {
		t.Fatalf("PowerCut 正常分闸应成功，got %v", err)
	}
	view, _ := s.State("L01")
	if view.State != model.StateOff {
		t.Fatalf("分闸成功后状态 = %q，want %q", view.State, model.StateOff)
	}
	if !sw.isTripped("L01") {
		t.Fatalf("开关应已分闸")
	}
	if offs := bus.offEvents(); len(offs) != 1 {
		t.Fatalf("正常断电应发布 1 条 StateOff 事件，got %d", len(offs))
	}
}
