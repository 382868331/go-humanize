package humanize

import (
	"testing"
)

func TestGoletaHumanize009(t *testing.T) {
	if got := SIWithDigits(1234, 2, "B"); got != "1.23 kB" {
		t.Fatalf("got=%q", got)
	}
}
