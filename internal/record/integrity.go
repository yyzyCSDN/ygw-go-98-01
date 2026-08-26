package record

import (
	"github.com/cespare/xxhash/v2"
)

func Fingerprint(entry Entry) uint64 {
	return xxhash.Sum64String(FormatEntry(entry))
}

func FoldHash(sum uint64, next uint64) uint64 {
	return sum*1099511628211 ^ next
}
