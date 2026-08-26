package fault

func (d *Detector) Probe(ids []string, healthy func(string) bool) []string {
	faulted := make([]string, 0)
	for _, id := range ids {
		if !healthy(id) {
			_ = d.sink.MarkFault(id)
			faulted = append(faulted, id)
		}
	}
	return faulted
}
