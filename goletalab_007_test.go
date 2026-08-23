package humanize

import (
	"testing"
)

func TestGoletaHumanize007(t *testing.T) {
	if got := Ordinal(11); got != "11th" {
		t.Fatalf("got=%q", got)
	}
}
