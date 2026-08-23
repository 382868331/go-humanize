package humanize

import (
	"testing"
)

func TestGoletaHumanize004(t *testing.T) {
	if got := Ftoa(1.5); got != "1.5" {
		t.Fatalf("got=%q", got)
	}
}

func TestGoletaHumanize004Boundary(t *testing.T) {
	if got := Ftoa(12.25); got != "12.25" {
		t.Fatalf("got=%q", got)
	}
}
