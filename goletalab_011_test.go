package humanize

import (
	"testing"
)

func TestGoletaHumanize011(t *testing.T) {
	v, e := ParseBytes("1,234,567 B")
	if e != nil || v != 1234567 {
		t.Fatalf("v=%d e=%v", v, e)
	}
}
