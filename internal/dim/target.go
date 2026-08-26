package dim

func (c *Controller) Reset(group string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.targets, group)
}

func (c *Controller) Targets() map[string]int {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]int, len(c.targets))
	for group, level := range c.targets {
		out[group] = level
	}
	return out
}
