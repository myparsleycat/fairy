package win

import (
	"slices"
	"testing"
)

func TestDIBFormatOrder(t *testing.T) {
	for _, formats := range [][]uint32{
		{CF_UNICODETEXT, CF_DIB, CF_DIBV5},
		{CF_DIBV5, CF_UNICODETEXT, CF_DIB},
		{CF_UNICODETEXT},
	} {
		next := func(current uint32) uint32 {
			i := slices.Index(formats, current) + 1
			if i == len(formats) {
				return 0
			}
			return formats[i]
		}
		var after uint32
		for _, want := range formats {
			if want == CF_UNICODETEXT {
				continue
			}
			if got := nextDIBFormat(after, next); got != want {
				t.Fatalf("formats %v after %d: got %d, want %d", formats, after, got, want)
			}
			after = want
		}
		if got := nextDIBFormat(after, next); got != 0 {
			t.Fatalf("formats %v after %d: unexpected bitmap format %d", formats, after, got)
		}
	}
}
