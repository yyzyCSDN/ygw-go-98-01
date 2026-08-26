package dim

type Curve struct {
	Night  int `json:"night"`
	Peak   int `json:"peak"`
	MinDim int `json:"min_dim"`
}

func (c *Controller) ValidateLevel(level int, curve Curve) bool {
	if level < 0 || level > 100 {
		return false
	}
	if level > 0 && level < curve.MinDim {
		return false
	}
	if level > curve.Peak {
		return false
	}
	return true
}

func DefaultCurve() Curve {
	return Curve{Night: 60, Peak: 100, MinDim: 10}
}
