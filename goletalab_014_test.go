package humanize

import (
	"testing"
)

func TestGoletaHumanize014(t *testing.T) {
	if got := CommafWithDigits(1234.567, 2); got != "1,234.56" {
		t.Fatalf("got=%q", got)
	}
}

func TestGoletaHumanize014Boundary(t *testing.T) {
	if got := CommafWithDigits(9876.54, 1); got != "9,876.5" {
		t.Fatalf("got=%q", got)
	}
}
