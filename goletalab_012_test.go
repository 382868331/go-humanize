package humanize

import (
	"testing"
)

func TestGoletaHumanize012(t *testing.T) {
	if got := BytesN(82854982, 3); got != "82.8 MB" {
		t.Fatalf("got=%q", got)
	}
}

func TestGoletaHumanize012Boundary(t *testing.T) {
	if got := BytesN(123456789, 4); got != "123.5 MB" {
		t.Fatalf("got=%q", got)
	}
}
