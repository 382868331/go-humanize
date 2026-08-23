package humanize

import (
	"testing"
)

func TestGoletaHumanize013(t *testing.T) {
	if got := Commaf(-1234.5); got != "-1,234.5" {
		t.Fatalf("got=%q", got)
	}
}
