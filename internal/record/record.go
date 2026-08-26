package record

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type Entry struct {
	Timestamp int64
	SourceID  string
	Kind      string
	Detail    string
}

type Recorder struct {
	mu     sync.Mutex
	dir    string
	seq    uint64
	open   map[string]*os.File
	sum    uint64
	recent []Entry
}

func NewRecorder(dir string) *Recorder {
	return &Recorder{dir: dir, open: make(map[string]*os.File)}
}

func (r *Recorder) Append(entry Entry) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	path := filepath.Join(r.dir, fmt.Sprintf("run-%06d.log", r.seq))
	r.seq++
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	r.open[path] = file
	if _, err := fmt.Fprintln(file, FormatEntry(entry)); err != nil {
		return err
	}
	r.sum = FoldHash(r.sum, Fingerprint(entry))
	r.recent = append(r.recent, entry)
	return nil
}

func (r *Recorder) Release() error {
	return nil
}

func (r *Recorder) OpenHandles() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.open)
}

func (r *Recorder) Checksum() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.sum
}

func (r *Recorder) Recent() []Entry {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Entry, len(r.recent))
	copy(out, r.recent)
	return out
}

func (r *Recorder) Close() error {
	return r.Release()
}
