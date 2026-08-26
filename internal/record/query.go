package record

func (r *Recorder) ByKind(kind string) []Entry {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Entry, 0)
	for _, entry := range r.recent {
		if entry.Kind == kind {
			out = append(out, entry)
		}
	}
	return out
}

func (r *Recorder) BySource(sourceID string) []Entry {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Entry, 0)
	for _, entry := range r.recent {
		if entry.SourceID == sourceID {
			out = append(out, entry)
		}
	}
	return out
}
