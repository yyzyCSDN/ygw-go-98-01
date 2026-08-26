package fault

type FaultSink interface {
	MarkFault(id string) error
	ClearFault(id string) error
}

type Detector struct {
	sink    FaultSink
	history *History
}

func NewDetector(sink FaultSink) *Detector {
	return &Detector{sink: sink, history: NewHistory()}
}

func (d *Detector) MarkFault(id string) error {
	d.history.Add(id)
	return d.sink.MarkFault(id)
}

func (d *Detector) ClearFault(id string) error {
	return d.sink.ClearFault(id)
}

func (d *Detector) FaultedIDs() []string {
	return d.history.List()
}
