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

func TestGoletaHumanize001Boundary(t *testing.T) {
	got, err := ParseBytes("2.5 KiB")
	if err != nil || got != 2560 {
		t.Fatalf("got=%d err=%v", got, err)
	}
}
