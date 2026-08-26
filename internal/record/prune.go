package record

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func (r *Recorder) Prune(keep int) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	pattern := filepath.Join(r.dir, "run-*.log")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return 0
	}
	sort.Strings(matches)
	removed := 0
	for len(matches) > keep {
		path := matches[0]
		matches = matches[1:]
		if file, ok := r.open[path]; ok {
			_ = file.Close()
			delete(r.open, path)
		}
		if strings.HasPrefix(path, r.dir) {
			if err := os.Remove(path); err == nil {
				removed++
			}
		}
	}
	return removed
}
