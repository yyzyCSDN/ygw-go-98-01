package record

import (
	"fmt"
)

func FormatEntry(entry Entry) string {
	return fmt.Sprintf("%d|%s|%s|%s", entry.Timestamp, entry.SourceID, entry.Kind, entry.Detail)
}
