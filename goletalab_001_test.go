package humanize

import (
	"testing"
)

func TestGoletaHumanize001(t *testing.T) {
	got, err := ParseBytes("1 KiB")
	if err != nil || got != 1024 {
		t.Fatalf("got=%d err=%v", got, err)
	}
}
