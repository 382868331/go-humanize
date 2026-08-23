package humanize

import (
	"testing"
)

func TestGoletaHumanize017(t *testing.T) {
	v, e := ParseBigBytes("2 MB")
	if e != nil || v.String() != "2000000" {
		t.Fatalf("v=%v e=%v", v, e)
	}
}

func TestGoletaHumanize017Boundary(t *testing.T) {
	v, e := ParseBigBytes("3 GiB")
	if e != nil || v.String() != "3221225472" {
		t.Fatalf("v=%v e=%v", v, e)
	}
}
