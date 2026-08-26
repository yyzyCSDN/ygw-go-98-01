package dim

import (
	"sync"
)

type Actuator interface {
	SetLevel(group string, level int) error
}

type Controller struct {
	mu       sync.Mutex
	actuator Actuator
	targets  map[string]int
}

func New(actuator Actuator) *Controller {
	return &Controller{actuator: actuator, targets: make(map[string]int)}
}

func (c *Controller) Apply(group string, level int) error {
	if err := c.actuator.SetLevel(group, level); err != nil {
		return err
	}
	c.mu.Lock()
	c.targets[group] = level
	c.mu.Unlock()
	return nil
}

func (c *Controller) Target(group string) (int, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	level, ok := c.targets[group]
	return level, ok
}
