package humanize

import (
	"testing"
)

func TestGoletaHumanize008(t *testing.T) {
	v, p := ComputeSI(99)
	if v != 99 || p != "" {
		t.Fatalf("v=%v p=%q", v, p)
	}
}

func TestGoletaHumanize008Boundary(t *testing.T) {
	v, p := ComputeSI(999)
	if v != 999 || p != "" {
		t.Fatalf("v=%v p=%q", v, p)
	}
}
