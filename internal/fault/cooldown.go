package fault

import (
	"sync"
	"time"
)

type Cooldown struct {
	mu     sync.Mutex
	window time.Duration
	last   map[string]time.Time
}

func NewCooldown(window time.Duration) *Cooldown {
	return &Cooldown{window: window, last: make(map[string]time.Time)}
}

func (c *Cooldown) Allow(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	last, ok := c.last[id]
	now := time.Now()
	if ok && now.Sub(last) < c.window {
		return false
	}
	c.last[id] = now
	return true
}
