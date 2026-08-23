package humanize

import (
	"testing"
)

func TestGoletaHumanize007(t *testing.T) {
	if got := Ordinal(11); got != "11th" {
		t.Fatalf("got=%q", got)
	}
}

func TestGoletaHumanize007Boundary(t *testing.T) {
	if got := Ordinal(111); got != "111th" {
		t.Fatalf("got=%q", got)
	}
}
