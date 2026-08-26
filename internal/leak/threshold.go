package leak

type Threshold struct {
	AlarmMA int `json:"alarm_ma"`
}

func DefaultThreshold() Threshold {
	return Threshold{AlarmMA: 30}
}

func (p *Protect) Evaluate(id string, currentMA int, threshold Threshold) bool {
	if currentMA <= threshold.AlarmMA {
		return false
	}
	p.mu.Lock()
	state := p.states[id]
	p.mu.Unlock()
	if state == "tripped" {
		return false
	}
	return true
}
