package record

func (r *Recorder) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.recent)
}

func (r *Recorder) Latest() (Entry, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.recent) == 0 {
		return Entry{}, false
	}
	return r.recent[len(r.recent)-1], true
}
