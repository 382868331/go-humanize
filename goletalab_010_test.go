package humanize

import (
	"testing"
)

func TestGoletaHumanize010(t *testing.T) {
	v, u, e := ParseSI("2 kB")
	if e != nil || v != 2000 || u != "B" {
		t.Fatalf("v=%v u=%q e=%v", v, u, e)
	}
}

func TestGoletaHumanize010Boundary(t *testing.T) {
	v, u, e := ParseSI("3 MB")
	if e != nil || v != 3000000 || u != "B" {
		t.Fatalf("v=%v u=%q e=%v", v, u, e)
	}
}
