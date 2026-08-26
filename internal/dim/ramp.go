package dim

func (c *Controller) RampTarget(current int, target int, step int) int {
	if step <= 0 {
		return target
	}
	if current == target {
		return target
	}
	if current < target {
		next := current + step
		if next > target {
			next = target
		}
		return next
	}
	next := current - step
	if next < target {
		next = target
	}
	return next
}
