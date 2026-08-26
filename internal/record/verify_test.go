package record

import (
	"testing"
)

func TestRecordHandleReleasedAfterWrite(t *testing.T) {
	recorder := NewRecorder(t.TempDir())
	defer recorder.Close()
	for i := 0; i < 50; i++ {
		if err := recorder.Append(Entry{Timestamp: int64(i), SourceID: "L1", Kind: "switch", Detail: "L1"}); err != nil {
			t.Fatalf("append %d: %v", i, err)
		}
		if err := recorder.Release(); err != nil {
			t.Fatalf("release %d: %v", i, err)
		}
	}
	if handles := recorder.OpenHandles(); handles != 0 {
		t.Fatalf("file handle not released after write: %d open", handles)
	}
}
