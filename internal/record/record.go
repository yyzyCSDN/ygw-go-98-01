package record

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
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
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.open) == 0 {
		return nil
	}
	paths := make([]string, 0, len(r.open))
	for path := range r.open {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	var first error
	for _, path := range paths {
		file := r.open[path]
		if err := file.Sync(); err != nil && first == nil {
			first = err
		}
		if err := file.Close(); err != nil {
			if first == nil {
				first = err
			}
		}
		delete(r.open, path)
	}
	return first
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
