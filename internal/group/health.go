package group

type GroupHealth struct {
	Group    string `json:"group"`
	Members  int    `json:"members"`
	Faulted  int    `json:"faulted"`
	Local    int    `json:"local"`
	On       int    `json:"on"`
	Off      int    `json:"off"`
	Unstable bool   `json:"unstable"`
}

func (p *Policy) GroupHealth(group string, live LiveFunc) GroupHealth {
	ids := p.membersOf(group)
	health := GroupHealth{Group: group, Members: len(ids)}
	for _, id := range ids {
		view, ok := live(id)
		if !ok {
			health.Unstable = true
			continue
		}
		if view.Faulted {
			health.Faulted++
		}
		if view.Local {
			health.Local++
		}
		switch view.State {
		case "on":
			health.On++
		case "off":
			health.Off++
		}
	}
	health.Unstable = health.Unstable || health.Faulted > 0
	return health
}
