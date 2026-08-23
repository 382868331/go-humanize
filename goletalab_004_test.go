package humanize

import (
	"testing"
)

func TestGoletaHumanize004(t *testing.T) {
	if got := Ftoa(1.5); got != "1.5" {
		t.Fatalf("got=%q", got)
	}
}
